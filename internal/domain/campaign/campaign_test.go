package campaign_test

import (
	"testing"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/stretchr/testify/assert"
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