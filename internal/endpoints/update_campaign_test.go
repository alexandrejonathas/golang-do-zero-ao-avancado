package endpoints_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

var (
	contacts = []contract.UpdateContactRequest{{Email: faker.New().Address().Faker.Internet().Email()}}
)

func TestUpdateCampaignWithError(t *testing.T) {
	assert := assert.New(t)

	expectedId := uuid.NewString()

	// Arrange
	body := contract.UpdateCampaignRequest{
		Name:     faker.New().Lorem().Text(20),
		Content:  faker.New().Lorem().Text(50),
		Contacts: contacts,
	}

	serviceMock := new(ServiceMock)
	serviceMock.On("Update", mock.Anything, mock.Anything, "user-1").Return(errors.New("error"))

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	req, _ := http.NewRequest("PUT", "/"+expectedId, &buf)
	req = req.WithContext(endpoints.ContextWithUserID(req.Context(), "user-1"))
	res := httptest.NewRecorder()

	// Action
	_, _, err := handler.UpdateCampaign(res, req)

	// Assert
	assert.NotNil(err)

	serviceMock.AssertExpectations(t)
}

func TestUpdateCampaignWithSuccess(t *testing.T) {
	assert := assert.New(t)

	expectedId := uuid.NewString()

	// Arrange
	body := contract.UpdateCampaignRequest{
		Name:     faker.New().Lorem().Text(20),
		Content:  faker.New().Lorem().Text(50),
		Contacts: contacts,
	}

	serviceMock := new(ServiceMock)
	serviceMock.On("Update", mock.Anything, mock.MatchedBy(func(campaignDto *contract.UpdateCampaignRequest) bool {
		return campaignDto.Name == body.Name &&
			campaignDto.Content == body.Content
	}), "user-1").Return(nil)

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	req, _ := http.NewRequest("PUT", "/"+expectedId, &buf)
	req = req.WithContext(endpoints.ContextWithUserID(req.Context(), "user-1"))
	res := httptest.NewRecorder()

	// Action
	_, status, err := handler.UpdateCampaign(res, req)

	// Assert
	assert.Nil(err)
	assert.Equal(http.StatusNoContent, status)

	serviceMock.AssertExpectations(t)
}
