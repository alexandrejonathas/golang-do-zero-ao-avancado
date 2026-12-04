package campaign_test

import (
	"testing"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/stretchr/testify/assert"
)

func TestNewCampaign(t *testing.T) {
	assert := assert.New(t)
	//arrange
	emails := []string{"alexandrejonathas@gmail.com", "morganamorais25@gmail.com"}
	name := "Teste de campanha"
	content := "Isso é apenas um teste de campanha"
	now := time.Now().Add(-time.Minute)

	//action
	cp, _ := campaign.NewCampaign(name, content, emails)

	// assert
	assert.NotNil(cp.ID)
	assert.NotEmpty(cp.ID)
	assert.Equal(name, cp.Name)
	assert.Equal(content, cp.Content)
	assert.Equal(len(emails), len(cp.Contacts))
	assert.Greater(cp.CreatedAt, now)
}

func TestNewCampaignWithoutName(t *testing.T) {
	assert := assert.New(t)
	//arrange
	emails := []string{"alexandrejonathas@gmail.com", "morganamorais25@gmail.com"}
	name := ""
	content := "Isso é apenas um teste de campanha"

	//action
	_, err := campaign.NewCampaign(name, content, emails)
	assert.Error(err)
	assert.Equal("name is required", err.Error())
}

func TestNewCampaignWithoutContent(t *testing.T) {
	assert := assert.New(t)
	//arrange
	emails := []string{"alexandrejonathas@gmail.com", "morganamorais25@gmail.com"}
	name := "Teste de campanha"
	content := ""

	//action
	_, err := campaign.NewCampaign(name, content, emails)
	assert.Error(err)
	assert.Equal("content is required", err.Error())
}

func TestNewCampaignWithoutEmails(t *testing.T) {
	assert := assert.New(t)
	//arrange
	emails := []string{}
	name := "Teste de campanha"
	content := "Isso é apenas um teste de campanha"

	//action
	_, err := campaign.NewCampaign(name, content, emails)
	assert.Error(err)
	assert.Equal("emails is required", err.Error())
}