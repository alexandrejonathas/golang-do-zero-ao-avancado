package campaign_test

import (
	"errors"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func setUp() {
	repositoryMock = new(RepositoryMock)
	service = campaign.ServiceImpl{
		Repository: repositoryMock,
	}
}

func TestCreateCampaign(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Save", mock.MatchedBy(func(campaign *campaign.Campaign) bool {
		return campaign.Name == createCampaignRequest.Name &&
			campaign.Content == createCampaignRequest.Content &&
			len(campaign.Contacts) == len(createCampaignRequest.Contacts)
	})).Return(nil)

	id, err := service.Create(createCampaignRequest, userId)

	assert.NotNil(id)
	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCreateCampaignWithoutName(t *testing.T) {
	assert := assert.New(t)

	setUp()

	inavlidCampaign := contract.CreateCampaignRequest{
		Name: "",
		Content: faker.New().Lorem().Text(100),
		Contacts: createContactsRequest,
	}

	id, err := service.Create(&inavlidCampaign, userId)

	assert.Empty(id)
	assert.NotNil(err)
	assert.Equal("name is required with min 5", err.Error())
}

func TestCreateCampaignValidateErrorInRepositorySave(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Save", mock.Anything).Return(errs.ErrInternal)

	_, err := service.Create(createCampaignRequest, userId)

	assert.NotNil(err)
	assert.True(errors.Is(errs.ErrInternal, err))
	assert.Equal(errs.ErrInternal.Error(), err.Error())

	//Verifica ao final do test se todas as chamadas e configuradas no mock realmente aconteceram como combinado.
	repositoryMock.AssertExpectations(t)
}

func TestListCampaign(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("List", mock.Anything).Return(expectedList, nil)

	list, err := service.List()

	assert.Nil(err)
	assert.NotNil(list)
	assert.Equal(len(expectedList), len(list))

	repositoryMock.AssertExpectations(t)
}

func TestListCampaignReturnsError(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("List", mock.Anything).Return(nil, errs.ErrInternal)

	_, err := service.List()

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignFindById(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(expectedCampaign, nil)

	cp, err := service.FindById(uuid.NewString())

	assert.Nil(err)
	assert.NotNil(cp)
	assert.Equal(expectedCampaign.ID, cp.ID)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignFindByIdReturnError(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(nil, campaign.ErrNotFound)

	_, err := service.FindById(uuid.NewString())

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignDelete(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Delete", mock.Anything).Return(nil)

	err := service.Delete(uuid.NewString())

	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignDeleteReturnError(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Delete", mock.Anything).Return(campaign.ErrNotFound)

	err := service.Delete(uuid.NewString())

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignUpdate(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(expectedCampaign, nil)

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Update", mock.Anything, mock.Anything).Return(nil)

	err := service.Update(campaignId, updateCampaignRequest)

	assert.Nil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignUpdateReturnError(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("Delete", mock.Anything).Return(campaign.ErrNotFound)

	err := service.Delete(uuid.NewString())

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestCampaignUpdateNotFound(t *testing.T) {
	assert := assert.New(t)

	setUp()

	// Cria uma validação para retornar o valor esperado com base na validação
	repositoryMock.On("FindById", mock.Anything).Return(nil, campaign.ErrNotFound)

	err := service.Update(uuid.NewString(), updateCampaignRequest)

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestSendMailSuccess(t *testing.T) {
	assert := assert.New(t)

	setUp()

	repositoryMock.On("FindById", mock.Anything).Return(expectedCampaignSendEmail, nil)
	repositoryMock.On("Update", mock.Anything, mock.Anything).Return(nil)

	sentMail := false

	sendMail := func(cp *campaign.Campaign) error {
		if cp.ID == expectedCampaignSendEmail.ID {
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

	setUp()

	repositoryMock.On("FindById", mock.Anything).Return(expectedCampaign, nil)
	repositoryMock.On("Update", mock.Anything, mock.Anything).Return(nil)

	expectedMessage := "error sent mail"

	sendMail := func(cp *campaign.Campaign) error {
		return errors.New(expectedMessage)
	}

	service.SendMail = sendMail

	err := service.Start(uuid.NewString())

	assert.NotNil(err)
	assert.Equal(expectedMessage, err.Error())
}