package endpoints

import (
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/go-chi/chi"
	"github.com/go-chi/render"
)

func (h *Handler) UpdateCampaign(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	id := chi.URLParam(r, "id")

	var campaignDto contract.UpdateCampaignRequest
	render.DecodeJSON(r.Body, &campaignDto)

	err := h.CampaignService.Update(id, &campaignDto)

	return nil, http.StatusNoContent, err
}