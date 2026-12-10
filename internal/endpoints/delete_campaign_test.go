package endpoints_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/go-chi/chi"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestDeleteCampaign(t *testing.T) {
	assert := assert.New(t)

	expectedId := uuid.NewString()

	serviceMock := new(ServiceMock)
	serviceMock.On("Delete", expectedId).Return(nil)

	// Simula o parâmetro que o roteador chi colocaria no contexto.
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", expectedId)

	req, _ := http.NewRequest("DELETE", "/"+expectedId, nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))

	res := httptest.NewRecorder()

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	_, status, _ := handler.DeleteCampaign(res, req)

	assert.Equal(http.StatusNoContent, status)

	serviceMock.AssertExpectations(t)
}

func TestDeleteCampaignReturnsError(t *testing.T) {
	assert := assert.New(t)

	expectedId := uuid.NewString()
	expectedError := campaign.ErrNotFound

	serviceMock := new(ServiceMock)
	serviceMock.On("Delete", expectedId).Return(expectedError)

	// Simula o parâmetro que o roteador chi colocaria no contexto.
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", expectedId)

	req, _ := http.NewRequest("DELETE", "/"+expectedId, nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext))

	res := httptest.NewRecorder()

	handler := endpoints.Handler{
		CampaignService: serviceMock,
	}

	_, _, err := handler.DeleteCampaign(res, req)

	assert.ErrorIs(expectedError, err)

	serviceMock.AssertExpectations(t)
}