package mail

import (
	"strings"
	"testing"
)

func TestWelcomeMessage(t *testing.T) {
	msg, err := WelcomeMessage("user@example.com", "Jane Doe", "user@example.com", "https://animit.dev/")
	if err != nil {
		t.Fatalf("WelcomeMessage() error = %v", err)
	}
	if len(msg.To) != 1 || msg.To[0] != "user@example.com" {
		t.Fatalf("unexpected recipients: %#v", msg.To)
	}
	if !strings.Contains(msg.Subject, "Welcome to Animit") {
		t.Errorf("unexpected subject: %q", msg.Subject)
	}
	for _, want := range []string{
		"<!DOCTYPE html>",
		"Welcome to Animit",
		"Jane Doe",
		"user@example.com",
		`href="https://animit.dev"`,
		"Sign in to Animit",
		"You received this email",
	} {
		if !strings.Contains(msg.HTML, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	for _, want := range []string{
		"Hi Jane Doe,",
		"https://animit.dev",
		"temporary password",
	} {
		if !strings.Contains(msg.Text, want) {
			t.Errorf("Text missing %q", want)
		}
	}
}

func TestPasswordResetMessage(t *testing.T) {
	msg, err := PasswordResetMessage("user@example.com", "Jane Doe", "123456", "https://animit.dev", 10)
	if err != nil {
		t.Fatalf("PasswordResetMessage() error = %v", err)
	}
	for _, want := range []string{
		"<!DOCTYPE html>",
		"Reset your password",
		"123456",
		"Expires in 10 minutes",
		`href="https://animit.dev/forgot-password"`,
	} {
		if !strings.Contains(msg.HTML, want) {
			t.Errorf("HTML missing %q", want)
		}
	}
	for _, want := range []string{"123456", "expires in 10 minutes", "https://animit.dev/forgot-password"} {
		if !strings.Contains(msg.Text, want) {
			t.Errorf("Text missing %q", want)
		}
	}
}

func TestTemplatesEscapeUserInput(t *testing.T) {
	msg, err := WelcomeMessage("user@example.com", `<script>alert("x")</script>`, "user@example.com", "https://animit.dev")
	if err != nil {
		t.Fatalf("WelcomeMessage() error = %v", err)
	}
	if strings.Contains(msg.HTML, "<script>") {
		t.Fatal("HTML template did not escape user-controlled name")
	}
	if !strings.Contains(msg.HTML, "&lt;script&gt;") {
		t.Error("expected escaped name in HTML")
	}
}
