package services

import (
	"context"
	"fmt"
	"net/smtp"
)

type EmailService struct {
	Sender   string
	Password string
	SmtpHost string
	SmtpPort string
}

type SendEmailRequest struct {
	Receiver string
	Subject  string
	Body     string
}

func NewEmailService(sender, password, host, port string) *EmailService {
	return &EmailService{
		Sender:   sender,
		Password: password,
		SmtpHost: host,
		SmtpPort: port,
	}
}

func (e *EmailService) SendEmail(ctx context.Context, payload SendEmailRequest) error {
	mime := "MIME-version: 1.0;\r\nContent-Type: text/html; charset=\"UTF-8\";\r\n\r\n"
	//body := "<html><body><h1>Hello!</h1><p>This email was sent using Go's <b>net/smtp</b> package.</p></body></html>"
	message := []byte(payload.Subject + mime + payload.Body)

	// authentication
	auth := smtp.PlainAuth("", e.Sender, e.Password, e.SmtpHost)

	to := []string{payload.Receiver}

	// sending email
	err := smtp.SendMail(e.SmtpHost+":"+e.SmtpPort, auth, e.Sender, to, message)
	if err != nil {
		return fmt.Errorf("Failed to send email: %v", err)
	}

	return nil
}
