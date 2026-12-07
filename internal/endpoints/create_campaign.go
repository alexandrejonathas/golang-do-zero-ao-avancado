package endpoints

import (
	"errors"
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/go-chi/render"
)

func (h *Handler) CreateCampaign(w http.ResponseWriter, r *http.Request) {
	var newCampaignDto contract.NewCampaignDto
	render.DecodeJSON(r.Body, &newCampaignDto)

	id, err := h.CampaignService.Create(&newCampaignDto)
	if err != nil {
		if errors.Is(err, errs.ErrInternal) {
			render.Status(r, 500)
		} else {
			render.Status(r, 400)
		}
		render.JSON(w, r, map[string]string{"error": err.Error()})
		return
	}

	location := r.Host+r.RequestURI+"/"+id

	w.Header().Set("Location", location)

	render.Status(r, 201)
	render.JSON(w, r, newCampaignDto)
}