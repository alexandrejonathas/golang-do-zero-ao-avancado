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

func TestStartCampaign(t *testing.T) {
	expectedID := uuid.NewString()
	serviceMock := new(ServiceMock)
	serviceMock.On("Start", expectedID, "user-1").Return(nil)

	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", expectedID)
	req := httptest.NewRequest(http.MethodPut, "/"+expectedID, nil)
	req = req.WithContext(endpoints.ContextWithUserID(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext), "user-1"))

	handler := endpoints.Handler{CampaignService: serviceMock}
	body, status, err := handler.StartCampaign(httptest.NewRecorder(), req)

	assert.Nil(t, body)
	assert.Equal(t, http.StatusNoContent, status)
	assert.NoError(t, err)
	serviceMock.AssertExpectations(t)
}

func TestStartCampaignReturnsError(t *testing.T) {
	expectedID := uuid.NewString()
	expectedError := campaign.ErrInvalidStatus
	serviceMock := new(ServiceMock)
	serviceMock.On("Start", expectedID, "user-1").Return(expectedError)

	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("id", expectedID)
	req := httptest.NewRequest(http.MethodPut, "/"+expectedID, nil)
	req = req.WithContext(endpoints.ContextWithUserID(context.WithValue(req.Context(), chi.RouteCtxKey, routeContext), "user-1"))

	handler := endpoints.Handler{CampaignService: serviceMock}
	body, status, err := handler.StartCampaign(httptest.NewRecorder(), req)

	assert.Nil(t, body)
	assert.Equal(t, http.StatusNoContent, status)
	assert.ErrorIs(t, err, expectedError)
	serviceMock.AssertExpectations(t)
}
