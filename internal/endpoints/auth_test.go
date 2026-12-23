package endpoints_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/stretchr/testify/assert"
	"golang.org/x/oauth2"
)

type authTransport func(*http.Request) (*http.Response, error)

func (f authTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestAuthRejectsRequests(t *testing.T) {
	for _, tc := range []struct {
		name, authorization string
		transport           authTransport
		status              int
		body                string
	}{
		{"missing token", "", nil, http.StatusUnauthorized, "unauthorized"},
		{"provider unavailable", "Bearer token", func(*http.Request) (*http.Response, error) { return nil, errors.New("unavailable") }, http.StatusInternalServerError, "error to connect the provider"},
		{"invalid provider response", "Bearer invalid", func(r *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: http.NoBody, Request: r}, nil
		}, http.StatusInternalServerError, "error to connect the provider"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.authorization)
			if tc.transport != nil {
				req = req.WithContext(context.WithValue(req.Context(), oauth2.HTTPClient, &http.Client{Transport: tc.transport}))
			}
			res := httptest.NewRecorder()
			endpoints.Auth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected next handler") })).ServeHTTP(res, req)
			assert.Equal(t, tc.status, res.Code)
			assert.True(t, strings.Contains(res.Body.String(), tc.body))
		})
	}
}

func TestUserIDFromContext(t *testing.T) {
	id, ok := endpoints.UserIDFromContext(context.Background())
	assert.False(t, ok)
	assert.Empty(t, id)
	id, ok = endpoints.UserIDFromContext(endpoints.ContextWithUserID(context.Background(), "user-1"))
	assert.True(t, ok)
	assert.Equal(t, "user-1", id)
}

func TestAuthRejectsInvalidToken(t *testing.T) {
	t.Setenv("PROVIDER_HOST", "provider")
	t.Setenv("PROVIDER_PORT", "8080")
	t.Setenv("PROVIDER_NAME", "test")
	transport := authTransport(func(r *http.Request) (*http.Response, error) {
		body := `{"issuer":"http://provider:8080/realms/test","jwks_uri":"http://provider:8080/keys"}`
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer invalid")
	req = req.WithContext(context.WithValue(req.Context(), oauth2.HTTPClient, &http.Client{Transport: transport}))
	res := httptest.NewRecorder()
	endpoints.Auth(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("unexpected next handler") })).ServeHTTP(res, req)
	assert.Equal(t, http.StatusForbidden, res.Code)
}
