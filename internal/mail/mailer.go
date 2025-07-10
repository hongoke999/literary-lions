package mail

import (
	"fmt"
	"net/smtp"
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

func (m *Mailer) SendVerificationEmail(to, username, token string) error {
	subject := "Verify your Literary Lions account"
	body := fmt.Sprintf(`
		Hello %s,
		
		Please verify your email by clicking this link:
		http://localhost:8080/verify?token=%s
		
		The link will expire in 24 hours.
		
		Thanks,
		The Literary Lions Team
	`, username, token)
	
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
	`, username, token)
	
	return m.sendEmail(to, subject, body)
}

func (m *Mailer) sendEmail(to, subject, body string) error {
	// In development, use a simple connection without auth or TLS
	if os.Getenv("APP_ENV") == "development" {
		return m.sendInsecureEmail(to, subject, body)
	}
	
	// In production, use authenticated SMTP with TLS
	auth := smtp.PlainAuth("", m.Username, m.Password, m.Host)
	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", 
		m.From, to, subject, body)
	
	return smtp.SendMail(
		fmt.Sprintf("%s:%d", m.Host, m.Port),
		auth,
		m.From,
		[]string{to},
		[]byte(msg),
	)
}

// sendInsecureEmail sends email without TLS for development
func (m *Mailer) sendInsecureEmail(to, subject, body string) error {
	client, err := smtp.Dial(fmt.Sprintf("%s:%d", m.Host, m.Port))
	if err != nil {
		return err
	}
	defer client.Close()

	// Set the sender and recipient
	if err := client.Mail(m.From); err != nil {
		return err
	}
	if err := client.Rcpt(to); err != nil {
		return err
	}

	// Send the email body
	w, err := client.Data()
	if err != nil {
		return err
	}
	defer w.Close()

	msg := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\n\r\n%s", 
		m.From, to, subject, body)

	if _, err := w.Write([]byte(msg)); err != nil {
		return err
	}

	return client.Quit()
}