package endpoints

import (
	"net/http"
)

func (h *Handler) ListCampaign(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	list, err := h.CampaignService.List()
	
	if err != nil {
		return nil, 0, err
	}

	return ToListCampaignResponse(list), http.StatusOK, nil
}