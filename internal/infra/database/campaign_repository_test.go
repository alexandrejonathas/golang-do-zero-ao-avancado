package database_test

import (
	"testing"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/database"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
)

func TestCampaignRepositorySave(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	assert.Equal(1, len(repository.Campaigns))
}

func TestCampaignRepositoryList(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	list, _ := repository.List()

	assert.Equal(2, len(list))
}

func TestCampaignRepositoryFindById(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	campaignExpected := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	}

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	repository.Save(&campaignExpected)

	cp, _ := repository.FindById(campaignExpected.ID)

	assert.Equal(campaignExpected.ID, cp.ID)
}

func TestCampaignRepositoryFindByIdReturnNotFound(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	campaignExpected := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	}

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	repository.Save(&campaignExpected)

	_, err := repository.FindById("xpto")

	assert.NotNil(err)
}

func TestCampaignRepositoryDelete(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	campaignExpected := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	}

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	repository.Save(&campaignExpected)

	err := repository.Delete(campaignExpected.ID)

	assert.Nil(err)
}

func TestCampaignRepositoryDeleteReturnNotFound(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	campaignExpected := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	}

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	repository.Save(&campaignExpected)

	err := repository.Delete("xpto")

	assert.NotNil(err)
}

func TestCampaignRepositoryUpdate(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	campaignExpected := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	}

	repository.Save(&campaignExpected)

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	campaignExpected.Name = "Nome atualizado"
	campaignExpected.Content = "Conteudo atualizado"

	err := repository.Update(campaignExpected.ID, &campaignExpected)

	assert.Nil(err)
}

func TestCampaignRepositoryUpdateReturnNotFound(t * testing.T) {
	assert := assert.New(t)

	repository := database.CampaignRepository{}

	campaignExpected := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),

	}
	repository.Save(&campaignExpected)

	repository.Save(&campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: []campaign.Contact{
			{Email: faker.New().Internet().Email()},
		},
		CreatedAt: time.Now(),
	})

	err := repository.Update("xpto", &campaignExpected)

	assert.NotNil(err)
}