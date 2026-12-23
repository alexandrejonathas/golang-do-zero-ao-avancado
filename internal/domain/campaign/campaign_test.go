package campaign_test

import (
	"testing"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCampaign(t *testing.T) {
	assert := assert.New(t)
	//arrange

	now := time.Now().Add(-time.Minute)

	//action
	cp, _ := campaign.NewCampaign(name, content, createContactsRequest, userId)

	// assert
	assert.NotNil(cp.ID)
	assert.NotEmpty(cp.ID)
	assert.Equal(name, cp.Name)
	assert.Equal(content, cp.Content)
	assert.Equal(len(createContactsRequest), len(cp.Contacts))
	assert.Equal(campaign.StatusPending, cp.Status)
	assert.Greater(cp.CreatedAt, now)
}

func TestNewCampaignWithoutName(t *testing.T) {
	assert := assert.New(t)
	//arrange
	name := ""
	errorMessage := "name is required with min 5"

	//action
	_, err := campaign.NewCampaign(name, content, createContactsRequest, userId)
	assert.Error(err)
	assert.Equal(errorMessage, err.Error())
}

func TestNewCampaignWithNameGreaterThanMaxLength(t *testing.T) {
	assert := assert.New(t)
	//arrange
	name := fake.Lorem().Text(31)
	errorMessage := "name is required with max 30"

	//action
	_, err := campaign.NewCampaign(name, content, createContactsRequest, userId)
	assert.Error(err)
	assert.Equal(errorMessage, err.Error())
}

func TestNewCampaignWithoutContent(t *testing.T) {
	assert := assert.New(t)
	//arrange
	content := ""
	errorMessage := "content is required with min 20"

	//action
	_, err := campaign.NewCampaign(name, content, createContactsRequest, userId)
	assert.Error(err)
	assert.Equal(errorMessage, err.Error())
}

func TestNewCampaignWithContentGreaterThanMaxLength(t *testing.T) {
	assert := assert.New(t)
	//arrange
	content := fake.Lorem().Text(1050)
	errorMessage := "content is required with max 1024"

	//action
	_, err := campaign.NewCampaign(name, content, createContactsRequest, userId)
	assert.Error(err)
	assert.Equal(errorMessage, err.Error())
}

func TestNewCampaignWithoutEmails(t *testing.T) {
	assert := assert.New(t)
	//arrange
	contacts := []contract.CreateContactRequest{}
	errorMessage := "contacts is required with min 1"

	//action
	_, err := campaign.NewCampaign(name, content, contacts, userId)
	assert.Error(err)
	assert.Equal(errorMessage, err.Error())
}

func TestNewCampaignWithoutUserId(t *testing.T) {
	assert := assert.New(t)
	//arrange
	errorMessage := "createdby is required"

	//action
	_, err := campaign.NewCampaign(name, content, createContactsRequest, "")
	assert.Error(err)
	assert.Equal(errorMessage, err.Error())
}

func TestCampaignStatusTransitions(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to campaign.Status
		call     func(*campaign.Campaign) error
		valid    bool
	}{
		{"start pending", campaign.StatusPending, campaign.StatusStarted, (*campaign.Campaign).Start, true},
		{"start started", campaign.StatusStarted, campaign.StatusStarted, (*campaign.Campaign).Start, false},
		{"cancel pending", campaign.StatusPending, campaign.StatusCanceled, (*campaign.Campaign).Cancel, true},
		{"cancel done", campaign.StatusDone, campaign.StatusDone, (*campaign.Campaign).Cancel, false},
		{"done started", campaign.StatusStarted, campaign.StatusDone, (*campaign.Campaign).Done, true},
		{"done pending", campaign.StatusPending, campaign.StatusPending, (*campaign.Campaign).Done, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &campaign.Campaign{Status: tc.from}
			err := tc.call(c)
			if tc.valid {
				assert.NoError(t, err)
			} else {
				assert.ErrorIs(t, err, campaign.ErrInvalidStatus)
			}
			assert.Equal(t, tc.to, c.Status)
		})
	}
}
func TestCampaignUpdateContactScenarios(t *testing.T) {
	for _, tc := range []struct {
		name         string
		contacts     []contract.UpdateContactRequest
		campaignName string
		errorText    string
	}{
		{"new contact", []contract.UpdateContactRequest{{Email: "new@example.com"}}, "Valid name", ""},
		{"duplicate contact", []contract.UpdateContactRequest{{ID: "contact-1", Email: "a@example.com"}, {ID: "contact-1", Email: "b@example.com"}}, "Valid name", "duplicate contact"},
		{"unknown contact", []contract.UpdateContactRequest{{ID: "unknown", Email: "a@example.com"}}, "Valid name", "does not belong"},
		{"invalid fields", []contract.UpdateContactRequest{{ID: "contact-1", Email: "a@example.com"}}, "", "name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cp, err := campaign.NewCampaign("Valid name", "Valid content for campaign", []contract.CreateContactRequest{{Email: "a@example.com"}}, "user")
			require.NoError(t, err)
			cp.Contacts[0].ID = "contact-1"
			original := *cp
			err = cp.Update(tc.campaignName, "Valid content for campaign", tc.contacts)
			if tc.errorText != "" {
				require.ErrorContains(t, err, tc.errorText)
				assert.Equal(t, original, *cp)
			} else {
				require.NoError(t, err)
				assert.NotEmpty(t, cp.Contacts[0].ID)
				assert.Equal(t, cp.ID, cp.Contacts[0].CampaignID)
			}
		})
	}
}

func TestPendingRejectsInvalidStatus(t *testing.T) {
	cp := campaign.Campaign{Status: campaign.StatusDone}
	assert.ErrorIs(t, cp.Pending(), campaign.ErrInvalidStatus)
	assert.Equal(t, campaign.StatusDone, cp.Status)
}
