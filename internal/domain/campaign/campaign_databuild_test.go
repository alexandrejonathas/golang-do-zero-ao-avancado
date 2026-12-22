package campaign_test

import (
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

	contacts = []contract.CreateContactRequest{
		{Email: faker.New().Person().Contact().Email},
	}

	createContacts = []contract.CreateContactRequest{
		{Email: faker.New().Person().Contact().Email},
	}

	newCampaign = contract.CreateCampaignRequest{
		Name: "Teste de campanha",
		Content: "Teste de conteudo agora precisa ter no minimo 20 linhas",
		Contacts: createContacts,
	}

	updateContacts = []contract.UpdateContactRequest{
		{
			ID: uuid.NewString(),
			Email: faker.New().Person().Contact().Email,
		},
	}

	expectedCampaign, _ = campaign.NewCampaign(
		faker.New().App().Name(),
		faker.New().Lorem().Text(1024),
		contacts,
		uuid.NewString(),
	)
)