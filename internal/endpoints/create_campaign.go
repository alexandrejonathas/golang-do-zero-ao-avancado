package endpoints

import (
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/go-chi/render"
)

func (h *Handler) CreateCampaign(w http.ResponseWriter, r *http.Request) (interface{}, int, error) {
	var campaignRequest contract.CampaignRequest
	render.DecodeJSON(r.Body, &campaignRequest)

	ID, err := h.CampaignService.Create(&campaignRequest)

	if err != nil {
		return nil, 0, err
	}

	w.Header().Set("Location", r.RequestURI+"/"+ID)

	return contract.CampaignResponse{
		ID: ID,
		Name: campaignRequest.Name,
		Content: campaignRequest.Content,
		Emails: campaignRequest.Emails,
	}, http.StatusCreated, err
}