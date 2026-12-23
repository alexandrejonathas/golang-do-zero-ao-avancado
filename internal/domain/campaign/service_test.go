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
		Name:     "",
		Content:  faker.New().Lorem().Text(100),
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

	err := service.Update(campaignId, updateCampaignRequest, userId)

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

	err := service.Update(uuid.NewString(), updateCampaignRequest, userId)

	assert.NotNil(err)

	repositoryMock.AssertExpectations(t)
}

func TestSendEmail(t *testing.T) {
	for _, tc := range []struct {
		name      string
		sendErr   error
		updateErr error
		status    campaign.Status
	}{
		{"success", nil, nil, campaign.StatusDone},
		{"send error retains started status", errors.New("send failed"), nil, campaign.StatusStarted},
		{"repository error", nil, errors.New("update failed"), campaign.StatusDone},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := new(RepositoryMock)
			cp := &campaign.Campaign{ID: "campaign-1", Status: campaign.StatusStarted}
			svc := campaign.ServiceImpl{Repository: repo, SendMail: func(got *campaign.Campaign) error { assert.Same(t, cp, got); return tc.sendErr }}
			if tc.sendErr == nil {
				repo.On("Update", cp.ID, mock.Anything).Return(tc.updateErr).Once()
			}
			err := svc.SendEmail(cp)
			if tc.sendErr != nil {
				assert.ErrorIs(t, err, tc.sendErr)
			} else {
				assert.ErrorIs(t, err, tc.updateErr)
			}
			assert.Equal(t, tc.status, cp.Status)
			repo.AssertExpectations(t)
		})
	}
}

func TestFetchCampaignsToBeSent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := new(RepositoryMock)
		repo.On("FetchCampaignsToBeSent").Return(expectedList, nil).Once()
		svc := campaign.ServiceImpl{Repository: repo}
		got, err := svc.FetchCampaignsToBeSent()
		assert.NoError(t, err)
		assert.Equal(t, expectedList, got)
		repo.AssertExpectations(t)
	})
	t.Run("repository error", func(t *testing.T) {
		repo := new(RepositoryMock)
		repo.On("FetchCampaignsToBeSent").Return(nil, errors.New("database error")).Once()
		svc := campaign.ServiceImpl{Repository: repo}
		got, err := svc.FetchCampaignsToBeSent()
		assert.ErrorIs(t, err, errs.ErrInternal)
		assert.Nil(t, got)
		repo.AssertExpectations(t)
	})
}

func TestServiceTransitions(t *testing.T) {
	for _, operation := range []string{"start", "cancel"} {
		for _, scenario := range []string{"success", "find error", "invalid status", "update error"} {
			t.Run(operation+"/"+scenario, func(t *testing.T) {
				repo := new(RepositoryMock)
				svc := campaign.ServiceImpl{Repository: repo, SendMail: func(*campaign.Campaign) error { return errors.New("send failed") }}
				cp := &campaign.Campaign{ID: "id", Status: campaign.StatusPending}
				expectedErr := errors.New("repository error")
				if scenario == "find error" {
					repo.On("FindById", cp.ID).Return(nil, expectedErr).Once()
				} else {
					if scenario == "invalid status" {
						cp.Status = campaign.StatusDone
					}
					repo.On("FindById", cp.ID).Return(cp, nil).Once()
					if scenario == "success" {
						repo.On("Update", cp.ID, mock.Anything).Return(nil).Once()
					}
					if scenario == "update error" {
						repo.On("Update", cp.ID, mock.Anything).Return(expectedErr).Once()
					}
				}
				var err error
				if operation == "start" {
					err = svc.Start(cp.ID, "user-1")
				} else {
					err = svc.Cancel(cp.ID, "user-1")
				}
				switch scenario {
				case "success":
					assert.NoError(t, err)
					if operation == "start" {
						assert.Equal(t, campaign.StatusStarted, cp.Status)
					} else {
						assert.Equal(t, campaign.Status(campaign.StatusCanceled), cp.Status)
					}
				case "invalid status":
					assert.ErrorIs(t, err, campaign.ErrInvalidStatus)
				default:
					assert.ErrorIs(t, err, expectedErr)
				}
				repo.AssertExpectations(t)
			})
		}
	}
}

func TestServiceUpdateErrors(t *testing.T) {
	t.Run("invalid campaign", func(t *testing.T) {
		repo := new(RepositoryMock)
		repo.On("FindById", "id").Return(&campaign.Campaign{ID: "id"}, nil).Once()
		svc := campaign.ServiceImpl{Repository: repo}
		assert.Error(t, svc.Update("id", &contract.UpdateCampaignRequest{}, "user-1"))
		repo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything)
		repo.AssertExpectations(t)
	})
	t.Run("repository error", func(t *testing.T) {
		repo := new(RepositoryMock)
		cp, err := campaign.NewCampaign("Campaign", "A valid campaign content", []contract.CreateContactRequest{{Email: "test@example.com"}}, "user")
		assert.NoError(t, err)
		repo.On("FindById", cp.ID).Return(cp, nil).Once()
		expectedErr := errors.New("update failed")
		repo.On("Update", cp.ID, mock.Anything).Return(expectedErr).Once()
		svc := campaign.ServiceImpl{Repository: repo}
		request := &contract.UpdateCampaignRequest{Name: "Campaign updated", Content: "A valid campaign content", Contacts: []contract.UpdateContactRequest{{ID: cp.Contacts[0].ID, Email: "test@example.com"}}}
		assert.ErrorIs(t, svc.Update(cp.ID, request, "user-1"), expectedErr)
		repo.AssertExpectations(t)
	})
}
