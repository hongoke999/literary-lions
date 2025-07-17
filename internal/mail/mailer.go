package mail

import (
	"fmt"
	"log"
	"net/smtp"
	"strings"
    "os"
)

type Mailer struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
}

func NewMailer(host string, port int, username, password, from string) *Mailer {
	return &Mailer{
		Host:     host,
		Port:     port,
		Username: username,
		Password: password,
		From:     from,
	}
}

// TestConnection verifies SMTP server connectivity
func (m *Mailer) TestConnection() error {
	c, err := smtp.Dial(m.addr())
	if err != nil {
		return fmt.Errorf("SMTP dial failed: %w", err)
	}
	defer c.Close()
	
	if err := c.Hello("localhost"); err != nil {
		return fmt.Errorf("SMTP EHLO failed: %w", err)
	}
	return nil
}

func (m *Mailer) SendVerificationEmail(to, username, token string) error {
    appURL := os.Getenv("APP_URL")  // Get from environment
    if appURL == "" {
        appURL = "http://localhost:8080"  // Fallback for local dev
    }

	subject := "Verify your Literary Lions account"
	body := fmt.Sprintf(`
Hello %s,

Please verify your email by clicking this link:
http://localhost:8080/verify?token=%s

The link will expire in 24 hours.

Thanks,
The Literary Lions Team
`, strings.TrimSpace(username), token)

	return m.sendEmail(to, subject, body)
}

func (m *Mailer) SendPasswordResetEmail(to, username, token string) error {
	subject := "Password Reset Request"
	body := fmt.Sprintf(`
Hello %s,

You requested to reset your password. Click this link to proceed:
http://localhost:8080/reset-password?token=%s

The link will expire in 1 hour.

If you didn't request this, please ignore this email.

Thanks,
The Literary Lions Team
`, strings.TrimSpace(username), token)

	return m.sendEmail(to, subject, body)
}

func (m *Mailer) sendEmail(to, subject, body string) error {
    // Add debug logging
    log.Printf("Connecting to SMTP server at %s:%d", m.Host, m.Port)
    
    // Create the message with proper headers
    msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s",
        m.From, to, subject, body)

    // Connect to the SMTP server
    c, err := smtp.Dial(m.addr())
    if err != nil {
        return fmt.Errorf("SMTP connection failed: %w", err)
    }
    defer c.Close()

    // Set the sender and recipient
    if err := c.Mail(m.From); err != nil {
        return fmt.Errorf("MAIL FROM failed: %w", err)
    }
    if err := c.Rcpt(to); err != nil {
        return fmt.Errorf("RCPT TO failed: %w", err)
    }

    // Send the email body
    wc, err := c.Data()
    if err != nil {
        return fmt.Errorf("DATA command failed: %w", err)
    }
    defer wc.Close()

    if _, err = fmt.Fprintf(wc, msg); err != nil {
        return fmt.Errorf("message writing failed: %w", err)
    }

    log.Printf("Email successfully sent to %s", to)
    return nil
}

func (m *Mailer) addr() string {
	return fmt.Sprintf("%s:%d", m.Host, m.Port)
}