package endpoints

import (
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/go-chi/render"
)

func (h *Handler) CreateCampaign(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	var newCampaignDto contract.NewCampaignDto
	render.DecodeJSON(r.Body, &newCampaignDto)

	ID, err := h.CampaignService.Create(&newCampaignDto)

	return map[string]string{"ID": ID}, http.StatusCreated, err
}