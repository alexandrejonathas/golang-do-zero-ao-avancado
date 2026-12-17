package endpoints_test

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
)

var (
	expectedId = uuid.NewString()
	userId = uuid.NewString()
	expectedContact = contract.CreateContactRequest{Email: faker.New().Person().Contact().Email}

	body = contract.CreateCampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(50),
		Contacts: []contract.CreateContactRequest{expectedContact},
	}

	expectedCampaign = campaign.Campaign{
		ID: expectedId,
		Name: body.Name,
		Content: body.Content,
		Contacts: []campaign.Contact{{ID: uuid.NewString(), Email: expectedContact.Email, CampaignID: expectedId}},
	}
)