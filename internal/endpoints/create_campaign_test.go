package endpoints_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateCampaignWithError(t *testing.T) {
	assert := assert.New(t)

	// Arrange
	body := contract.CreateCampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(50),
		Contacts: []contract.CreateContactRequest{{Email: faker.New().Person().Contact().Email}},
	}

	serviceMock := new(ServiceMock)
	serviceMock.On("Create", mock.Anything).Return("", errors.New("error"))

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	req, _ := http.NewRequest("POST", "/", &buf)
	res := httptest.NewRecorder()

	// Action
	_, _, err := handler.CreateCampaign(res, req)

	// Assert
	assert.NotNil(err)
	
	serviceMock.AssertExpectations(t)
}

func TestCreateCampaignWithSuccess(t *testing.T) {
	assert := assert.New(t)

	expectedContact := contract.CreateContactRequest{Email: faker.New().Person().Contact().Email}
	// Arrange
	body := contract.CreateCampaignRequest{
		Name: faker.New().Lorem().Text(20),
		Content: faker.New().Lorem().Text(50),
		Contacts: []contract.CreateContactRequest{expectedContact},
	}

	expectedId := uuid.NewString()

	expectedCampaign := campaign.Campaign{
		ID: expectedId,
		Name: body.Name,
		Content: body.Content,
		Contacts: []campaign.Contact{{ID: uuid.NewString(), Email: expectedContact.Email, CampaignID: expectedId}},
	}

	serviceMock := new(ServiceMock)
	serviceMock.On("Create", mock.MatchedBy(func(newCampaignDto *contract.CreateCampaignRequest) bool{
		return newCampaignDto.Name == body.Name &&
			newCampaignDto.Content == body.Content
	})).Return(&expectedCampaign, nil)

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	req, _ := http.NewRequest("POST", "/", &buf)
	res := httptest.NewRecorder()

	// Action
	_, status, err := handler.CreateCampaign(res, req)

	// Assert
	assert.Nil(err)
	assert.Equal(http.StatusCreated, status)
	
	serviceMock.AssertExpectations(t)
}