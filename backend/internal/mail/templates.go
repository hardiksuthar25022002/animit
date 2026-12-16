package mail

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

const emailLayoutHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="color-scheme" content="light">
  <meta name="supported-color-schemes" content="light">
  <title>{{.Title}}</title>
  <style>
    @media (max-width: 480px) {
      .email-pad { padding-left: 20px !important; padding-right: 20px !important; }
      .email-heading { font-size: 22px !important; line-height: 28px !important; }
    }
  </style>
</head>
<body style="margin:0;padding:0;background-color:#f4f4f5;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Helvetica,Arial,sans-serif;color:#18181b;">
  <div style="display:none;max-height:0;overflow:hidden;opacity:0;mso-hide:all;">{{.Preheader}}</div>
  <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="background-color:#f4f4f5;padding:32px 12px;">
    <tr>
      <td align="center">
        <table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="max-width:560px;background-color:#ffffff;border:1px solid #e4e4e7;border-radius:16px;overflow:hidden;">
          <tr>
            <td class="email-pad" style="padding:28px 32px 0 32px;">
              <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                <tr>
                  <td width="32" height="32" align="center" valign="middle" style="width:32px;height:32px;background-color:#18181b;border-radius:8px;color:#ffffff;font-size:15px;font-weight:700;line-height:32px;">A</td>
                  <td style="padding-left:10px;font-size:17px;font-weight:700;letter-spacing:-0.02em;color:#18181b;">Animit</td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td class="email-pad" style="padding:24px 32px 8px 32px;">
              {{.Content}}
            </td>
          </tr>
          <tr>
            <td class="email-pad" style="padding:24px 32px 28px 32px;">
              <hr style="margin:0 0 16px 0;border:0;border-top:1px solid #e4e4e7;">
              <p style="margin:0;font-size:12px;line-height:18px;color:#71717a;">{{.FooterReason}}</p>
              <p style="margin:4px 0 0 0;font-size:12px;line-height:18px;color:#a1a1aa;">
                Animit &middot; <a href="{{.AppURL}}" target="_blank" style="color:#71717a;text-decoration:underline;">{{.AppURL}}</a>
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`

const welcomeBodyHTML = `<h1 class="email-heading" style="margin:0;font-size:24px;line-height:32px;font-weight:700;letter-spacing:-0.02em;color:#18181b;">Welcome to Animit</h1>
<p style="margin:16px 0 0 0;font-size:15px;line-height:24px;color:#3f3f46;">Hi {{.Name}},</p>
<p style="margin:12px 0 0 0;font-size:15px;line-height:24px;color:#3f3f46;">An administrator created an Animit account for you. Use the temporary password they shared with you to sign in. You will be asked to choose a new password right away.</p>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:20px 0 0 0;background-color:#fafafa;border:1px solid #e4e4e7;border-radius:10px;">
  <tr>
    <td style="padding:14px 16px;">
      <p style="margin:0;font-size:11px;line-height:16px;font-weight:600;letter-spacing:0.06em;text-transform:uppercase;color:#71717a;">Account email</p>
      <p style="margin:4px 0 0 0;font-size:14px;line-height:20px;font-weight:600;color:#18181b;word-break:break-all;">{{.Email}}</p>
    </td>
  </tr>
</table>
<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:24px 0 0 0;">
  <tr>
    <td align="center" style="border-radius:8px;background-color:#18181b;">
      <a href="{{.ButtonURL}}" target="_blank" style="display:inline-block;padding:12px 24px;font-size:15px;line-height:20px;font-weight:600;color:#ffffff;text-decoration:none;border-radius:8px;">Sign in to Animit</a>
    </td>
  </tr>
</table>
<p style="margin:20px 0 0 0;font-size:13px;line-height:20px;color:#71717a;">If you were not expecting this invitation, you can safely ignore this email.</p>`

const passwordResetBodyHTML = `<h1 class="email-heading" style="margin:0;font-size:24px;line-height:32px;font-weight:700;letter-spacing:-0.02em;color:#18181b;">Reset your password</h1>
<p style="margin:16px 0 0 0;font-size:15px;line-height:24px;color:#3f3f46;">Hi {{.Name}},</p>
<p style="margin:12px 0 0 0;font-size:15px;line-height:24px;color:#3f3f46;">We received a request to reset your Animit password. Enter this one-time code to choose a new password:</p>
<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:20px 0 0 0;background-color:#fafafa;border:1px solid #e4e4e7;border-radius:10px;">
  <tr>
    <td align="center" style="padding:18px 16px;">
      <p style="margin:0;font-size:11px;line-height:16px;font-weight:600;letter-spacing:0.06em;text-transform:uppercase;color:#71717a;">Verification code</p>
      <p style="margin:8px 0 0 0;font-family:'SFMono-Regular',Consolas,'Liberation Mono',Menlo,monospace;font-size:32px;line-height:40px;font-weight:700;letter-spacing:8px;color:#18181b;">{{.Code}}</p>
      <p style="margin:8px 0 0 0;font-size:12px;line-height:18px;color:#71717a;">Expires in {{.ExpiresMinutes}} minutes</p>
    </td>
  </tr>
</table>
<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:24px 0 0 0;">
  <tr>
    <td align="center" style="border-radius:8px;background-color:#18181b;">
      <a href="{{.ButtonURL}}" target="_blank" style="display:inline-block;padding:12px 24px;font-size:15px;line-height:20px;font-weight:600;color:#ffffff;text-decoration:none;border-radius:8px;">Reset password</a>
    </td>
  </tr>
</table>
<p style="margin:20px 0 0 0;font-size:13px;line-height:20px;color:#71717a;">If you did not request a password reset, you can safely ignore this email. Your password will not change and this code will expire on its own.</p>`

var (
	layoutTemplate       = template.Must(template.New("layout").Parse(emailLayoutHTML))
	welcomeBodyTemplate  = template.Must(template.New("welcome_body").Parse(welcomeBodyHTML))
	passwordBodyTemplate = template.Must(template.New("password_reset_body").Parse(passwordResetBodyHTML))
)

func renderEmail(title, preheader, footerReason, appURL, bodyHTML string) (string, error) {
	var buf bytes.Buffer
	err := layoutTemplate.Execute(&buf, struct {
		Title        string
		Preheader    string
		FooterReason string
		AppURL       string
		Content      template.HTML
	}{
		Title:        title,
		Preheader:    preheader,
		FooterReason: footerReason,
		AppURL:       appURL,
		Content:      template.HTML(bodyHTML),
	})
	if err != nil {
		return "", fmt.Errorf("render email layout: %w", err)
	}
	return buf.String(), nil
}

func executeBody(tmpl *template.Template, data any) (string, error) {
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("render email body: %w", err)
	}
	return buf.String(), nil
}

func normalizeAppURL(appURL string) string {
	return strings.TrimRight(strings.TrimSpace(appURL), "/")
}

// WelcomeMessage builds the invite/account-created email in HTML and plain text.
func WelcomeMessage(to, name string, email, appURL string) (Message, error) {
	baseURL := normalizeAppURL(appURL)
	body, err := executeBody(welcomeBodyTemplate, struct{ Name, Email, ButtonURL string }{
		Name:      name,
		Email:     email,
		ButtonURL: baseURL,
	})
	if err != nil {
		return Message{}, err
	}
	htmlBody, err := renderEmail(
		"Welcome to Animit",
		"Your Animit account is ready. Sign in and choose a new password.",
		"You received this email because an administrator created an Animit account for you.",
		baseURL,
		body,
	)
	if err != nil {
		return Message{}, err
	}

	textBody := fmt.Sprintf(
		"Hi %s,\n\nAn administrator created an Animit account for you (%s).\nUse the temporary password they shared with you to sign in; you will be asked to choose a new password right away.\n\nSign in: %s\n\nIf you were not expecting this invitation, you can safely ignore this email.\n",
		name, email, baseURL,
	)

	return Message{
		To:      []string{to},
		Subject: "Welcome to Animit — your account is ready",
		Text:    textBody,
		HTML:    htmlBody,
	}, nil
}

// PasswordResetMessage builds the OTP password-reset email in HTML and plain text.
func PasswordResetMessage(to, name, code, appURL string, expiresMinutes int) (Message, error) {
	baseURL := normalizeAppURL(appURL)
	resetURL := baseURL + "/forgot-password"
	body, err := executeBody(passwordBodyTemplate, struct {
		Name           string
		Code           string
		ExpiresMinutes int
		ButtonURL      string
	}{
		Name:           name,
		Code:           code,
		ExpiresMinutes: expiresMinutes,
		ButtonURL:      resetURL,
	})
	if err != nil {
		return Message{}, err
	}
	htmlBody, err := renderEmail(
		"Your Animit password reset code",
		fmt.Sprintf("Your Animit verification code is %s. It expires in %d minutes.", code, expiresMinutes),
		"You received this email because a password reset was requested for your Animit account.",
		baseURL,
		body,
	)
	if err != nil {
		return Message{}, err
	}

	textBody := fmt.Sprintf(
		"Hi %s,\n\nWe received a request to reset your Animit password. Use this one-time code to choose a new password:\n\n  %s\n\nThis code expires in %d minutes.\n\nReset your password: %s\n\nIf you did not request a password reset, you can safely ignore this email. Your password will not change and this code will expire on its own.\n",
		name, code, expiresMinutes, resetURL,
	)

	return Message{
		To:      []string{to},
		Subject: "Your Animit password reset code",
		Text:    textBody,
		HTML:    htmlBody,
	}, nil
}
