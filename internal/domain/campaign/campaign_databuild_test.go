package campaign_test

import (
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
)

var (

	fake = faker.New()
	name = fake.Lorem().Text(30)
	content = fake.Lorem().Text(500)
	userId = uuid.NewString()
	campaignId = uuid.NewString()
	contactId = uuid.NewString()

	repositoryMock *RepositoryMock
	service campaign.ServiceImpl

	createContactsRequest = []contract.CreateContactRequest{
		{Email: faker.New().Person().Contact().Email},
	}


	createCampaignRequest = &contract.CreateCampaignRequest{
		Name: "Teste de campanha",
		Content: "Teste de conteudo agora precisa ter no minimo 20 linhas",
		Contacts: createContactsRequest,
	}

	updateContactsRequest = []contract.UpdateContactRequest{
		{
			ID: contactId,
			Email: faker.New().Person().Contact().Email,
		},
	}

	updateCampaignRequest = &contract.UpdateCampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: updateContactsRequest,
	}	

	expectedContacts = []campaign.Contact{
		{ ID: contactId, Email: faker.New().Person().Contact().Email, CampaignID: campaignId },
	}

	expectedCampaign = &campaign.Campaign{
		ID: campaignId,
		Name: faker.New().App().Name(),
		Content: faker.New().Lorem().Text(1024),
		Contacts: expectedContacts,
		Status: campaign.StatusPending,
		CreatedBy: userId,
		CreatedAt: time.Now(),
	}

	contactsSendEmail = []contract.CreateContactRequest{
		{Email: faker.New().Person().Contact().Email},
	}	

	expectedCampaignSendEmail, _ = campaign.NewCampaign(
		faker.New().App().Name(),
		faker.New().Lorem().Text(1024),
		contactsSendEmail,
		userId,
	)	

	expectedList = []campaign.Campaign{
		{
			ID: uuid.NewString(),
			Name: faker.New().Lorem().Text(10),
			Content: faker.New().Lorem().Text(50),
			CreatedAt: time.Now(),
		},
		{
			ID: uuid.NewString(),
			Name: faker.New().Lorem().Text(10),
			Content: faker.New().Lorem().Text(50),
			CreatedAt: time.Now(),
		},
	}

)