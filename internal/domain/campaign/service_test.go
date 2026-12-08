package campaign_test

import (
	"errors"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	newCampaign = contract.NewCampaignDto{
		Name: "Teste de campanha",
		Content: "Teste de conteudo agora precisa ter no minimo 20 linhas",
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

func (r *repositoryMock) List() ([]campaign.Campaign, error) {
	args := r.Called()
	return nil, args.Error(0)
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

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	id, err := service.Create(&newCampaign)

	assert.NotNil(id)
	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCreateCampaignWithoutName(t *testing.T) {
	assert := assert.New(t)

	inavlidCampaign := contract.NewCampaignDto{
		Name: "",
		Content: "Teste de conteudo",
		Emails: []string{"alexandrejonathas@gmail.com"},
	}

	// Instancia o mock
	repositoryMock := new(repositoryMock)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	id, err := service.Create(&inavlidCampaign)

	assert.Empty(id)
	assert.NotNil(err)
	assert.Equal("name is required with min 5", err.Error())
}

func TestCreateCampaignValidateErrorInRepositorySave(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(repositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Save", mock.Anything).Return(errs.ErrInternal)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	id, err := service.Create(&newCampaign)

	assert.NotNil(id)
	assert.NotNil(err)
	assert.True(errors.Is(errs.ErrInternal, err))
	assert.Equal(errs.ErrInternal.Error(), err.Error())
	
	//Verifica ao final do test se todas as chamadas e configuradas no mock realmente aconteceram como combinado.
	repositoryMock.AssertExpectations(t)
}