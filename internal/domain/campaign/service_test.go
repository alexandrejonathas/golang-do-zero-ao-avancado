package campaign_test

import (
	"errors"
	"testing"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	newCampaign = contract.CampaignRequest{
		Name: "Teste de campanha",
		Content: "Teste de conteudo agora precisa ter no minimo 20 linhas",
		Emails: []string{faker.New().Person().Contact().Email},
	}
)

func TestCreateCampaign(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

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

	inavlidCampaign := contract.CampaignRequest{
		Name: "",
		Content: faker.New().Lorem().Text(100),
		Emails: []string{faker.New().Person().Contact().Email},
	}

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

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
	repositoryMock := new(RepositoryMock)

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

func TestListCampaign(t *testing.T) {
	assert := assert.New(t)

	expectedList := []campaign.Campaign{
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

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("List", mock.Anything).Return(expectedList, nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	list, err := service.List()

	assert.Nil(err)
	assert.NotNil(list)
	assert.Equal(len(expectedList), len(list))

	repositoryMock.AssertExpectations(t)
}

func TestListCampaignReturnsError(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("List", mock.Anything).Return(nil, errs.ErrInternal)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	_, err := service.List()

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignFindById(t *testing.T) {
	assert := assert.New(t)

	expectedCampaign := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(10),
		Content: faker.New().Lorem().Text(50),
		CreatedAt: time.Now(),
	}

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(&expectedCampaign, nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	cp, err := service.FindById(uuid.NewString())

	assert.Nil(err)
	assert.NotNil(cp)
	assert.Equal(expectedCampaign.ID, cp.ID)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignFindByIdReturnError(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(nil, campaign.ErrNotFound)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	_, err := service.FindById(uuid.NewString())

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignDelete(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Delete", mock.Anything).Return(nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	err := service.Delete(uuid.NewString())

	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignDeleteReturnError(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Delete", mock.Anything).Return(campaign.ErrNotFound)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	err := service.Delete(uuid.NewString())

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignUpdate(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	expectedCampaign := campaign.Campaign{
		ID: uuid.NewString(),
		Name: faker.New().Lorem().Text(10),
		Content: faker.New().Lorem().Text(50),
		CreatedAt: time.Now(),
	}	
	
	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(&expectedCampaign, nil)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Update", mock.Anything).Return(nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	err := service.Update(uuid.NewString(), &contract.CampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Emails: []string{faker.New().Internet().Email()},
	})

	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignUpdateReturnError(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Delete", mock.Anything).Return(campaign.ErrNotFound)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	err := service.Delete(uuid.NewString())

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignUpdateNotFound(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)	
	
	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(nil, campaign.ErrNotFound)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	err := service.Update(uuid.NewString(), &contract.CampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Emails: []string{faker.New().Internet().Email()},
	})

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}