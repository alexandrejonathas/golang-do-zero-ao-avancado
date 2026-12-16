package endpoints

import (
	"errors"
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/go-chi/render"
)

type EndpointFunc func(w http.ResponseWriter, r *http.Request) (interface{}, int, error)

func HandlerError(endpointFunc EndpointFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		obj, status, err := endpointFunc(w, r)

		if err != nil {
			if errors.Is(err, errs.ErrInternal) {
				render.Status(r, 500)
			} else if (errors.Is(err, campaign.ErrNotFound)) {
				render.Status(r, 404)
			} else if (errors.Is(err, errs.ErrForeignKeyViolated) || errors.Is(err, campaign.ErrInvalidStatus)) {
				render.Status(r, 422)
			} else {
				render.Status(r, 400)
			}
			render.JSON(w, r, map[string]string{"error": err.Error()})
			return
		}

		render.Status(r, status)

		if obj != nil {
			render.JSON(w, r, obj)
			return
		}

		w.WriteHeader(status)
	})
}