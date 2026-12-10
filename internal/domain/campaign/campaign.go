package campaign

import (
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/google/uuid"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusStarted Status = "started"
	StatusDone Status = "done"
)
type Contact struct {
	ID string
	Email string `validate:"email"`
	CampaignID string
}

type Campaign struct {
	ID string `validate:"required"`
	Name string `validate:"min=5,max=30"`
	Content string `validate:"min=20,max=1024"`
	Contacts []Contact `validate:"min=1,dive"`
	Status Status `validate:"required,oneof=pending started done"`
	CreatedAt time.Time `validate:"required"`
}

func NewCampaign(name string, content string, emails []string) (*Campaign, error) {

	contacts := make([]Contact, len(emails))

	for i, email := range emails {
		contacts[i].ID = uuid.NewString()
		contacts[i].Email = email
	}

	campaign := Campaign{
		ID: uuid.New().String(),
		Name: name,
		Content: content,
		Contacts: contacts,
		Status: StatusPending,
		CreatedAt: time.Now(),
	}

	err := errs.ValidateStruct(campaign)

	if err != nil {
		return nil, err
	}

	return &campaign, nil
}