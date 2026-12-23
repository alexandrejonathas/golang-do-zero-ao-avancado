package campaign

import (
	"errors"
	"fmt"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/google/uuid"
)

type Status string

const (
	StatusPending Status = "pending"
	StatusStarted Status = "started"
	StatusDone Status = "done"
	StatusCanceled = "canceled"
)
type Contact struct {
	ID string `gorm:"size:50"`
	Email string `validate:"email" gorm:"size:150"`
	CampaignID string `gorm:"size:50"`
}

type Campaign struct {
	ID string `validate:"required" gorm:"size:50"`
	Name string `validate:"min=5,max=30" gorm:"size:100"`
	Content string `validate:"min=20,max=1024" gorm:"size:1024"`
	Contacts []Contact `validate:"min=1,dive" gorm:"constraint:OnDelete:CASCADE;"`
	Status Status `validate:"required,oneof=pending started done"`
	CreatedAt time.Time `validate:"required" gorm:"size:30"`
	CreatedBy string `validate:"required" gorm:"size:50"`
	UpdatedAt time.Time `gorm:"size:30"`
	UpdatedBy string `gorm:"size:50"`
}

func NewCampaign(name string, content string, contactsRequest []contract.CreateContactRequest, userId string) (*Campaign, error) {

	contacts := make([]Contact, len(contactsRequest))

	for i, contact := range contactsRequest {
		contacts[i].ID = uuid.NewString()
		contacts[i].Email = contact.Email
	}

	campaign := Campaign{
		ID: uuid.New().String(),
		Name: name,
		Content: content,
		Contacts: contacts,
		Status: StatusPending,
		CreatedAt: time.Now(),
		CreatedBy: userId,
	}

	err := errs.ValidateStruct(campaign)

	if err != nil {
		return nil, err
	}

	return &campaign, nil
}

func (c *Campaign) Update(name string, content string, inputs []contract.UpdateContactRequest, userId string) error {
	if len(inputs) == 0 {
		return errors.New("the campaign must have at least one contact")
	}

	existing := make(map[string]Contact, len(c.Contacts))
	for _, contact := range c.Contacts {
		existing[contact.ID] = contact
	}

	seen := make(map[string]bool, len(inputs))
	contacts := make([]Contact, 0, len(inputs))

	for _, input := range inputs {
		contact := Contact{
			ID:         input.ID,
			Email:      input.Email,
			CampaignID: c.ID,
		}

		if input.ID == "" {
			contact.ID = uuid.NewString()
		} else {
			if seen[input.ID] {
				return fmt.Errorf("duplicate contact: %s", input.ID)
			}
			seen[input.ID] = true

			if _, ok := existing[input.ID]; !ok {
				return fmt.Errorf(
					"contact %s does not belong to the campaign",
					input.ID,
				)
			}
		}

		contacts = append(contacts, contact)
	}

	// Valida uma cópia antes de alterar a campanha original.
	updated := *c
	updated.Name = name
	updated.Content = content
	updated.Contacts = contacts
	updated.UpdatedAt = time.Now()
	updated.UpdatedBy = userId

	if err := errs.ValidateStruct(updated); err != nil {
		return err
	}

	*c = updated
	return nil
}

func (c *Campaign) Start(userId string) error {
	if c.Status != StatusPending {
		return ErrInvalidStatus
	}

	c.Status = StatusStarted
	c.UpdatedAt = time.Now()
	c.UpdatedBy = userId

	return nil
}

func (c *Campaign) Cancel(userId string) error {
	if c.Status != StatusPending {
		return ErrInvalidStatus
	}

	c.Status = StatusCanceled
	c.UpdatedAt = time.Now()
	c.UpdatedBy = userId

	return nil
}

func (c *Campaign) Done() error {
	if c.Status != StatusStarted {
		return ErrInvalidStatus
	}
	c.Status = StatusDone
	return nil
}