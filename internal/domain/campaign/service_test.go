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


func TestCreateCampaign(t *testing.T) {
	assert := assert.New(t)

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Save", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		return campaign.Name == newCampaign.Name &&
			campaign.Content == newCampaign.Content &&
			len(campaign.Contacts) == len(newCampaign.Contacts)
	})).Return(nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	id, err := service.Create(&newCampaign, userId)

	assert.NotNil(id)
	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCreateCampaignWithoutName(t *testing.T) {
	assert := assert.New(t)

	inavlidCampaign := contract.CreateCampaignRequest{
		Name: "",
		Content: faker.New().Lorem().Text(100),
		Contacts: createContacts,
	}

	// Instancia o mock
	repositoryMock := new(RepositoryMock)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	id, err := service.Create(&inavlidCampaign, userId)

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

	_, err := service.Create(&newCampaign, userId)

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

	campaignId := uuid.NewString()
	contacts := make([]campaign.Contact, 0, len(updateContacts))

	for _, c := range updateContacts {
		contacts = append(contacts, campaign.Contact{
			ID: c.ID,
			Email: c.Email,
			CampaignID: campaignId,
		})
	}

	expectedCampaign := campaign.Campaign{
		ID: campaignId,
		Name: faker.New().Lorem().Text(10),
		Content: faker.New().Lorem().Text(50),
		Contacts: contacts,
		CreatedAt: time.Now(),
		Status: campaign.StatusPending,
		CreatedBy: userId,
	}	
	
	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(&expectedCampaign, nil)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Update", mock.Anything).Return(nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	err := service.Update(uuid.NewString(), &contract.UpdateCampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: updateContacts,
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

	err := service.Update(uuid.NewString(), &contract.UpdateCampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(100),
		Contacts: updateContacts,
	})

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestSendMailSuccess(t *testing.T) {
	assert := assert.New(t)

	repositoryMock := new(RepositoryMock)
	repositoryMock.On("FindById", mock.Anything).Return(expectedCampaign, nil)
	repositoryMock.On("Update", mock.Anything, mock.Anything).Return(nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	sentMail := false

	sendMail := func(cp *campaign.Campaign) error {
		if cp.ID == expectedCampaign.ID {
			sentMail = true
		}
		return nil
	}

	service.SendMail = sendMail

	err := service.Start(uuid.NewString())

	assert.Nil(err)
	assert.True(sentMail)
}

func TestSendMailWithError(t *testing.T) {
	assert := assert.New(t)

	repositoryMock := new(RepositoryMock)
	repositoryMock.On("FindById", mock.Anything).Return(expectedCampaign, nil)
	repositoryMock.On("Update", mock.Anything, mock.Anything).Return(nil)

	service := campaign.ServiceImpl{
		Repository: repositoryMock,
	}

	expectedMessage := "error sent mail"

	sendMail := func(cp *campaign.Campaign) error {
		return errors.New(expectedMessage)
	}

	service.SendMail = sendMail

	err := service.Start(uuid.NewString())
	
	assert.NotNil(err)
	assert.Equal(expectedMessage, err.Error())
}