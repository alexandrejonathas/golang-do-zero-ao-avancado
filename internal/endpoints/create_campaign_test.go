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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateCampaignWithError(t *testing.T) {
	assert := assert.New(t)

	// Arrange
	serviceMock := new(ServiceMock)
	serviceMock.On("Create", mock.Anything, mock.Anything).Return("", errors.New("error"))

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

	// Arrange
	serviceMock := new(ServiceMock)
	serviceMock.On("Create", mock.MatchedBy(func(newCampaignDto *contract.CreateCampaignRequest) bool{
		return newCampaignDto.Name == body.Name &&
			newCampaignDto.Content == body.Content
		}),
		mock.MatchedBy(func(id string)bool{
			return id == userId
		}),
	).Return(&expectedCampaign, nil)

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	var buf bytes.Buffer
	json.NewEncoder(&buf).Encode(body)

	req, _ := http.NewRequest("POST", "/", &buf)

	ctx := endpoints.ContextWithUserID(req.Context(), userId)

	req = req.WithContext(ctx)

	res := httptest.NewRecorder()

	// Action
	_, status, err := handler.CreateCampaign(res, req)

	// Assert
	assert.Nil(err)
	assert.Equal(http.StatusCreated, status)

	serviceMock.AssertExpectations(t)
}