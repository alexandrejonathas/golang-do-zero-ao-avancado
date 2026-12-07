package endpoints

import (
	"errors"
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/go-chi/render"
)

func (h *Handler) ListCampaign(w http.ResponseWriter, r *http.Request) {

	list, err := h.CampaignService.List()
	if err != nil {
		if errors.Is(err, errs.ErrInternal) {
			render.Status(r, 500)
		} else {
			render.Status(r, 400)
		}
		render.JSON(w, r, map[string]string{"error": err.Error()})
		return
	}

	render.Status(r, 200)
	render.JSON(w, r, list)
}