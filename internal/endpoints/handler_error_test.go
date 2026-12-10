package endpoints_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/stretchr/testify/assert"
)

func TestHandlerErrorReturnsInternalError(t *testing.T) {
	assert := assert.New(t)

	endpoint := func(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
		return nil, 0, errs.ErrInternal
	}

	handlerFunc := endpoints.HandlerError(endpoint)

	req, _ := http.NewRequest("GET", "/", nil)
	res := httptest.NewRecorder()

	handlerFunc.ServeHTTP(res, req)

	assert.Equal(http.StatusInternalServerError, res.Code)
	assert.Contains(res.Body.String(), errs.ErrInternal.Error())
}

func TestHandlerErrorReturnsValidationError(t *testing.T) {
	assert := assert.New(t)

	message := "{\"error\":\"name is required with min 5\"}\n"

	endpoint := func(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
		return nil, 0, errors.New("name is required with min 5")
	}

	handlerFunc := endpoints.HandlerError(endpoint)

	req, _ := http.NewRequest("GET", "/", nil)
	res := httptest.NewRecorder()

	handlerFunc.ServeHTTP(res, req)

	assert.Equal(http.StatusBadRequest, res.Code)
	assert.Contains(res.Body.String(), message)
}

func TestHandlerErrorReturnsNotFundError(t *testing.T) {
	assert := assert.New(t)

	endpoint := func(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
		return nil, 0, campaign.ErrNotFound
	}

	handlerFunc := endpoints.HandlerError(endpoint)

	req, _ := http.NewRequest("GET", "/", nil)
	res := httptest.NewRecorder()

	handlerFunc.ServeHTTP(res, req)

	assert.Equal(http.StatusNotFound, res.Code)
}

func TestHandlerErrorNoReturnsError(t *testing.T) {
	assert := assert.New(t)

	message := "{\"ID\":\"XPTO\"}\n"

	type BodyForTest struct {
		ID string
	}

	objectExpected := BodyForTest{ ID: "XPTO" }

	endpoint := func(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
		return objectExpected, 201, nil
	}

	handlerFunc := endpoints.HandlerError(endpoint)

	req, _ := http.NewRequest("POST", "/", nil)
	res := httptest.NewRecorder()

	handlerFunc.ServeHTTP(res, req)

	assert.Equal(http.StatusCreated, res.Code)
	assert.Contains(res.Body.String(), message)
}

