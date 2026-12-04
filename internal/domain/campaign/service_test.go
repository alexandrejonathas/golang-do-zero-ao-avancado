package campaign_test

import (
	"errors"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	newCampaign = contract.NewCampignDto{
		Name: "Teste de campanha",
		Content: "Teste de conteudo",
		Emails: []string{"alexandrejonathas@gmail.com"},
	}
)

// Cria uma struct para representar o mock do repository
type repositoryMock struct {
	mock.Mock
}

// Implementa o metodo da interface para poder realizar o mock
func (r *repositoryMock) Save(campaign *campaign.Campaign) error {
	args := r.Called(campaign)
	return args.Error(0)
}

func TestCreateCampaign(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(repositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Save", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		return campaign.Name == newCampaign.Name &&
			campaign.Content == newCampaign.Content &&
			len(campaign.Contacts) == len(newCampaign.Emails)
	})).Return(nil)

	service := campaign.Service{
		Repository: repositoryMock,
	}

	id, err := service.Create(&newCampaign)

	assert.NotNil(id)
	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCreateCampaignWithoutName(t *testing.T) {
	assert := assert.New(t)

	inavlidCampaign := contract.NewCampignDto{
		Name: "",
		Content: "Teste de conteudo",
		Emails: []string{"alexandrejonathas@gmail.com"},
	}

	// Instancia o mock
	repositoryMock := new(repositoryMock)

	service := campaign.Service{
		Repository: repositoryMock,
	}

	id, err := service.Create(&inavlidCampaign)

	assert.Empty(id)
	assert.NotNil(err)
	assert.Equal("name is required", err.Error())
}

func TestCreateCampaignValidateErrorInRepositorySave(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(repositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Save", mock.Anything).Return(errors.New("error to save on database"))

	service := campaign.Service{
		Repository: repositoryMock,
	}

	id, err := service.Create(&newCampaign)

	assert.NotNil(id)
	assert.NotNil(err)
	assert.Equal("error to save on database", err.Error())

	repositoryMock.AssertExpectations(t)
}