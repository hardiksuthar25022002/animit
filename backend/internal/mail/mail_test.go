package mail

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
)

func TestNewDisabledWithoutHost(t *testing.T) {
	m, err := New(Config{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if m.Enabled() {
		t.Fatal("expected mailer to be disabled")
	}
	if err := m.Send(context.Background(), Message{To: []string{"a@b.c"}}); err != ErrDisabled {
		t.Fatalf("Send() error = %v, want ErrDisabled", err)
	}
}

func TestNewValidatesConfig(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cases := []Config{
		{Host: "smtp.example.com", From: ""},
		{Host: "smtp.example.com", From: "not-an-email"},
		{Host: "smtp.example.com", From: "a@b.c", Port: 70000},
		{Host: "smtp.example.com", From: "a@b.c", TLS: "bogus"},
	}
	for _, cfg := range cases {
		if _, err := New(cfg, logger); err == nil {
			t.Errorf("New(%+v) expected error", cfg)
		}
	}
}

func TestSendPlainSMTP(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	got := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)
		w := bufio.NewWriter(conn)
		write := func(line string) {
			_, _ = w.WriteString(line + "\r\n")
			_ = w.Flush()
		}
		write("220 test ESMTP")
		var data strings.Builder
		inData := false
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			if inData {
				if line == ".\r\n" {
					inData = false
					write("250 OK")
					got <- data.String()
					continue
				}
				data.WriteString(line)
				continue
			}
			cmd := strings.ToUpper(strings.TrimSpace(line))
			switch {
			case strings.HasPrefix(cmd, "EHLO"), strings.HasPrefix(cmd, "HELO"):
				write("250-test")
				write("250 AUTH PLAIN")
			case strings.HasPrefix(cmd, "MAIL FROM"):
				write("250 OK")
			case strings.HasPrefix(cmd, "RCPT TO"):
				write("250 OK")
			case cmd == "DATA":
				inData = true
				write("354 End data with <CR><LF>.<CR><LF>")
			case cmd == "QUIT":
				write("221 Bye")
				return
			default:
				write("250 OK")
			}
		}
	}()

	host, port, _ := net.SplitHostPort(ln.Addr().String())
	portNum := 0
	for _, ch := range port {
		portNum = portNum*10 + int(ch-'0')
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	m, err := New(Config{
		Host:     host,
		Port:     portNum,
		From:     "no-reply@animit.dev",
		FromName: "Animit",
		TLS:      "none",
	}, logger)
	if err != nil {
		t.Fatal(err)
	}
	err = m.Send(context.Background(), Message{
		To:      []string{"user@example.com"},
		Subject: "Welcome",
		Text:    "Hello there",
		HTML:    "<p>Hello there</p>",
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	raw := <-got
	for _, want := range []string{"From: ", "To: user@example.com", "Subject: Welcome", "multipart/alternative", "text/plain", "text/html"} {
		if !strings.Contains(raw, want) {
			t.Errorf("message missing %q:\n%s", want, raw)
		}
	}
}
