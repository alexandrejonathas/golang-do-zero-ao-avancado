package endpoints

import (
	"net/http"
)

func (h *Handler) ListCampaign(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	list, err := h.CampaignService.List()
	
	return list, http.StatusOK, err
}