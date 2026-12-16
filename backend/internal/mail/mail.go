package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrDisabled = errors.New("smtp email is not configured")

// Config holds the SMTP connection settings. Leaving Host empty disables
// outbound email.
type Config struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	FromName string
	// TLS is one of "starttls" (usually port 587), "tls" (implicit TLS,
	// usually port 465) or "none" (plain SMTP, e.g. local Mailpit).
	TLS string
}

func (c Config) Enabled() bool {
	return strings.TrimSpace(c.Host) != ""
}

type Message struct {
	To      []string
	Subject string
	Text    string
	HTML    string
}

type Mailer struct {
	cfg         Config
	fromAddress string
	fromName    string
	logger      *slog.Logger
}

// New validates the SMTP configuration and returns a mailer. When SMTP_HOST
// is not set it returns a disabled mailer that does nothing.
func New(cfg Config, logger *slog.Logger) (*Mailer, error) {
	cfg.Host = strings.TrimSpace(cfg.Host)
	cfg.Username = strings.TrimSpace(cfg.Username)
	cfg.From = strings.TrimSpace(cfg.From)
	cfg.FromName = strings.TrimSpace(cfg.FromName)
	cfg.TLS = strings.ToLower(strings.TrimSpace(cfg.TLS))

	if !cfg.Enabled() {
		return &Mailer{cfg: cfg, logger: logger}, nil
	}

	if cfg.Port == 0 {
		cfg.Port = 587
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return nil, fmt.Errorf("invalid SMTP_PORT %d", cfg.Port)
	}

	if cfg.TLS == "" {
		cfg.TLS = "starttls"
		if cfg.Port == 465 {
			cfg.TLS = "tls"
		}
	}
	if cfg.TLS == "ssl" {
		cfg.TLS = "tls"
	}
	switch cfg.TLS {
	case "starttls", "tls", "none":
	default:
		return nil, fmt.Errorf("invalid SMTP_TLS %q (use starttls, tls or none)", cfg.TLS)
	}

	if cfg.From == "" {
		return nil, errors.New("SMTP_FROM must be set when SMTP_HOST is configured")
	}
	parsed, err := mail.ParseAddress(cfg.From)
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_FROM: %w", err)
	}
	fromName := cfg.FromName
	if fromName == "" {
		fromName = parsed.Name
	}

	return &Mailer{
		cfg:         cfg,
		fromAddress: parsed.Address,
		fromName:    fromName,
		logger:      logger,
	}, nil
}

func (m *Mailer) Enabled() bool {
	return m != nil && m.cfg.Enabled()
}

func (m *Mailer) Send(ctx context.Context, msg Message) error {
	if !m.Enabled() {
		return ErrDisabled
	}
	if len(msg.To) == 0 {
		return errors.New("no recipients")
	}
	if hasNewline(msg.Subject) {
		return errors.New("invalid email subject")
	}

	recipients := make([]string, 0, len(msg.To))
	for _, raw := range msg.To {
		if hasNewline(raw) {
			return errors.New("invalid recipient address")
		}
		parsed, err := mail.ParseAddress(strings.TrimSpace(raw))
		if err != nil {
			return fmt.Errorf("invalid recipient address %q: %w", raw, err)
		}
		recipients = append(recipients, parsed.Address)
	}

	raw, err := m.buildMessage(recipients, msg)
	if err != nil {
		return err
	}
	return m.send(ctx, recipients, raw)
}

func (m *Mailer) buildMessage(recipients []string, msg Message) ([]byte, error) {
	var buf bytes.Buffer
	fromHeader := (&mail.Address{Name: m.fromName, Address: m.fromAddress}).String()
	toHeader := strings.Join(recipients, ", ")
	domain := "animit.local"
	if at := strings.LastIndex(m.fromAddress, "@"); at >= 0 && at < len(m.fromAddress)-1 {
		domain = m.fromAddress[at+1:]
	}

	writeHeader := func(key, value string) {
		fmt.Fprintf(&buf, "%s: %s\r\n", key, value)
	}
	writeHeader("From", fromHeader)
	writeHeader("To", toHeader)
	writeHeader("Subject", mime.QEncoding.Encode("UTF-8", msg.Subject))
	writeHeader("Date", time.Now().Format(time.RFC1123Z))
	writeHeader("Message-ID", "<"+uuid.NewString()+"@"+domain+">")
	writeHeader("MIME-Version", "1.0")

	text := msg.Text
	html := msg.HTML
	if text == "" && html == "" {
		text = " "
	}

	switch {
	case text != "" && html != "":
		boundary := "animit-" + uuid.NewString()
		writeHeader("Content-Type", mime.FormatMediaType("multipart/alternative", map[string]string{"boundary": boundary}))
		buf.WriteString("\r\n")
		writePart(&buf, boundary, "text/plain; charset=UTF-8", text)
		writePart(&buf, boundary, "text/html; charset=UTF-8", html)
		fmt.Fprintf(&buf, "--%s--\r\n", boundary)
	case html != "":
		writeHeader("Content-Type", "text/html; charset=UTF-8")
		writeHeader("Content-Transfer-Encoding", "base64")
		buf.WriteString("\r\n")
		writeBase64Lines(&buf, html)
	default:
		writeHeader("Content-Type", "text/plain; charset=UTF-8")
		writeHeader("Content-Transfer-Encoding", "base64")
		buf.WriteString("\r\n")
		writeBase64Lines(&buf, text)
	}
	return buf.Bytes(), nil
}

func writePart(buf *bytes.Buffer, boundary, contentType, body string) {
	fmt.Fprintf(buf, "--%s\r\n", boundary)
	fmt.Fprintf(buf, "Content-Type: %s\r\n", contentType)
	buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
	writeBase64Lines(buf, body)
}

func writeBase64Lines(buf *bytes.Buffer, value string) {
	encoded := base64.StdEncoding.EncodeToString([]byte(value))
	for len(encoded) > 76 {
		buf.WriteString(encoded[:76])
		buf.WriteString("\r\n")
		encoded = encoded[76:]
	}
	buf.WriteString(encoded)
	buf.WriteString("\r\n")
}

func (m *Mailer) send(ctx context.Context, recipients []string, raw []byte) error {
	addr := net.JoinHostPort(m.cfg.Host, strconv.Itoa(m.cfg.Port))
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("connect smtp server: %w", err)
	}
	defer conn.Close()

	deadline := time.Now().Add(20 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if err := conn.SetDeadline(deadline); err != nil {
		return fmt.Errorf("set smtp deadline: %w", err)
	}

	host := m.cfg.Host
	if m.cfg.TLS == "tls" {
		tlsConn := tls.Client(conn, &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12})
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			return fmt.Errorf("smtp tls handshake: %w", err)
		}
		conn = tlsConn
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return fmt.Errorf("create smtp client: %w", err)
	}
	defer client.Close()

	if m.cfg.TLS == "starttls" {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("smtp server does not support STARTTLS")
		}
		if err := client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return fmt.Errorf("smtp starttls: %w", err)
		}
	}

	if m.cfg.Username != "" {
		auth := smtp.PlainAuth("", m.cfg.Username, m.cfg.Password, host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("smtp authenticate: %w", err)
		}
	}

	if err := client.Mail(m.fromAddress); err != nil {
		return fmt.Errorf("smtp MAIL FROM: %w", err)
	}
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("smtp RCPT TO %s: %w", recipient, err)
		}
	}

	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp DATA: %w", err)
	}
	if _, err := writer.Write(raw); err != nil {
		return fmt.Errorf("write smtp message: %w", err)
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("finish smtp message: %w", err)
	}
	if err := client.Quit(); err != nil && !errors.Is(err, net.ErrClosed) {
		return fmt.Errorf("smtp QUIT: %w", err)
	}
	return nil
}

func hasNewline(value string) bool {
	return strings.ContainsAny(value, "\r\n")
}
