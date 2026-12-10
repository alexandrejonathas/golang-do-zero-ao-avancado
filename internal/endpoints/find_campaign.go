package endpoints

import (
	"net/http"

	"github.com/go-chi/chi"
)

func (h *Handler) FindCampaignById(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	id := chi.URLParam(r, "id")
	
	cp, err := h.CampaignService.FindById(id)

	if err != nil {
		return nil, 0, err
	}

	return ToCampaignResponse(cp), http.StatusOK, nil
}