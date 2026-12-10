package endpoints_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/jaswdr/faker"
	"github.com/stretchr/testify/assert"
)

func TestFindCampaignReturnsCampaignById(t *testing.T) {
	assert := assert.New(t)

	expectedId := uuid.NewString()

	expectedCampaing := campaign.Campaign{
		ID: expectedId,
		Name: faker.New().Lorem().Text(10),
		Content: faker.New().Lorem().Text(50),
		CreatedAt: time.Now(),
	}

	serviceMock := new(ServiceMock)
	serviceMock.On("FindById", expectedId).Return(&expectedCampaing, nil)

	// Simula o parâmetro que o roteador chi colocaria no contexto.
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", expectedId)

	req, _ := http.NewRequest("GET", "/"+expectedId, nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))

	res := httptest.NewRecorder()

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	cp, status, _ := handler.FindCampaignById(res, req)

	assert.Equal(http.StatusOK, status)
	assert.NotNil(cp)
	assert.Equal(expectedId, cp.(contract.CampaignResponse).ID)

	serviceMock.AssertExpectations(t)
}

func TestFindCampaignReturnsErrorInCampaignById(t *testing.T) {
	assert := assert.New(t)

	expectedId := uuid.NewString()
	expectedError := campaign.ErrNotFound

	serviceMock := new(ServiceMock)
	serviceMock.On("FindById", expectedId).Return(nil, expectedError)

	// Simula o parâmetro que o roteador chi colocaria no contexto.
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", expectedId)

	req, _ := http.NewRequest("GET", "/"+expectedId, nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))

	res := httptest.NewRecorder()

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	cp, _, err := handler.FindCampaignById(res, req)

	assert.ErrorIs(expectedError, err)
	assert.Nil(cp)

	serviceMock.AssertExpectations(t)
}