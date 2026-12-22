package mail

import (
	"fmt"
	"os"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"gopkg.in/gomail.v2"
)

func SendMail(cp *campaign.Campaign) error {
	fmt.Println("Send mail...")

	emailUser := os.Getenv("EMAIL_USER")
	emailPassword := os.Getenv("EMAIL_PASSWORD")
	emailSmtp := os.Getenv("EMAIL_SMTP")

	dialer := gomail.NewDialer(emailSmtp, 587, emailUser, emailPassword)


	var emails []string
	for _, contact := range cp.Contacts {
		emails = append(emails, contact.Email)
	}

	message := gomail.NewMessage()
	message.SetHeader("From", emailUser)
	message.SetHeader("To", emails...)
	message.SetHeader("Subject", cp.Name)
	message.SetBody("text/html", cp.Content)

	return dialer.DialAndSend(message)
}