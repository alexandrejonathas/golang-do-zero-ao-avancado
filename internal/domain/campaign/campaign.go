package campaign

import (
	"time"

	"github.com/google/uuid"
)

type Contact struct {
	Email string
}

type Campaign struct {
	ID string
	Name string
	Content string
	Contacts []Contact
	CreatedAt time.Time
}

func NewCampaign(name string, content string, emails []string) *Campaign {
	
	contacts := make([]Contact, len(emails))

	for i, email := range emails {
		contacts[i].Email = email
	}
	
	return &Campaign{
		ID: uuid.New().String(),
		Name: name,
		Content: content,
		Contacts: contacts,
		CreatedAt: time.Now(),
	}
}