package endpoints

import (
	"net/http"

	"github.com/go-chi/chi"
)

func (h *Handler) CancelCampaign(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	id := chi.URLParam(r, "id")

	userId, _ := r.Context().Value(userIDKey).(string)
	
	err := h.CampaignService.Cancel(id, userId)

	return nil, http.StatusNoContent, err
}