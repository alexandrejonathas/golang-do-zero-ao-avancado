package endpoints_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/stretchr/testify/assert"
)

// JWT com a claim sub igual a "user-1"; a validação é feita pelo mock.
const authTestToken = "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ1c2VyLTEifQ.signature"

func mockValidaToken(t *testing.T, validationErr error) {
	t.Helper()
	original := endpoints.ValidaToken
	t.Cleanup(func() { endpoints.ValidaToken = original })
	endpoints.ValidaToken = func(token string, ctx context.Context) error {
		assert.Equal(t, authTestToken, token)
		assert.NotNil(t, ctx)
		return validationErr
	}
}

func TestAuthWithoutToken(t *testing.T) {
	original := endpoints.ValidaToken
	t.Cleanup(func() { endpoints.ValidaToken = original })
	endpoints.ValidaToken = func(string, context.Context) error {
		t.Error("ValidaToken não deveria ser chamada")
		return nil
	}
	handler := endpoints.Auth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("próximo handler não deveria ser chamado")
	}))

	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/", nil))

	assert.Equal(t, http.StatusUnauthorized, res.Code)
	assert.Contains(t, res.Body.String(), "unauthorized")
}

func TestAuthProviderError(t *testing.T) {
	mockValidaToken(t, fmt.Errorf("provider: %w", errs.ErrProviderConnect))
	handler := endpoints.Auth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("próximo handler não deveria ser chamado")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+authTestToken)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.Equal(t, http.StatusInternalServerError, res.Code)
	assert.Contains(t, res.Body.String(), errs.ErrProviderConnect.Error())
}

func TestAuthInvalidToken(t *testing.T) {
	validationErr := errors.New("invalid token")
	mockValidaToken(t, validationErr)
	handler := endpoints.Auth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("próximo handler não deveria ser chamado")
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+authTestToken)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.Equal(t, http.StatusForbidden, res.Code)
	assert.Contains(t, res.Body.String(), validationErr.Error())
}

func TestAuthValidToken(t *testing.T) {
	mockValidaToken(t, nil)
	calledNext := false
	handler := endpoints.Auth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calledNext = true
		userID, ok := endpoints.UserIDFromContext(r.Context())
		assert.True(t, ok)
		assert.Equal(t, "user-1", userID)
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+authTestToken)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	assert.True(t, calledNext)
	assert.Equal(t, http.StatusNoContent, res.Code)
}

func TestUserIDFromContext(t *testing.T) {
	id, ok := endpoints.UserIDFromContext(context.Background())
	assert.False(t, ok)
	assert.Empty(t, id)

	id, ok = endpoints.UserIDFromContext(endpoints.ContextWithUserID(context.Background(), "user-1"))
	assert.True(t, ok)
	assert.Equal(t, "user-1", id)
}
