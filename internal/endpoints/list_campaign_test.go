package endpoints_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)


func TestListCampaignReturnsSuccess(t *testing.T) {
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

	serviceMock := new(ServiceMock)
	serviceMock.On("List", mock.Anything).Return(expectedList, nil)

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	req, _ := http.NewRequest("GET", "/", nil)
	res := httptest.NewRecorder()

	list, status, err := handler.ListCampaign(res, req)

	assert.Nil(err)
	assert.Equal(200, status)
	assert.NotNil(list)
	assert.Equal(len(expectedList), len(list.([]contract.CampaignResponse)))

	serviceMock.AssertExpectations(t)
}

func TestListCampaignReturnsError(t *testing.T) {
	assert := assert.New(t)

	expectedList := []campaign.Campaign{}

	serviceMock := new(ServiceMock)
	serviceMock.On("List", mock.Anything).Return(expectedList, errors.New("error"))

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	req, _ := http.NewRequest("GET", "/", nil)
	res := httptest.NewRecorder()

	_, _, err := handler.ListCampaign(res, req)

	assert.NotNil(err)

	serviceMock.AssertExpectations(t)
}