package endpoints

import (
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/go-chi/render"
)

func (h *Handler) CreateCampaign(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	var campaignRequest contract.CreateCampaignRequest
	render.DecodeJSON(r.Body, &campaignRequest)

	userId, _ := r.Context().Value(userIDKey).(string)

	cp, err := h.CampaignService.Create(&campaignRequest, userId)

	if err != nil {
		return nil, 0, err
	}

	w.Header().Set("Location", r.RequestURI+"/"+cp.ID)

	return ToCampaignResponse(cp), http.StatusCreated, err
}