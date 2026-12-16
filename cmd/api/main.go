package main

import (
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/database"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(endpoints.Auth)

	db := database.PostgresConnection()
	
	campaignService := campaign.ServiceImpl{
		Repository: &database.CampaignRepository{
			DB: db,
		},
	}

	handler := endpoints.Handler{
		CampaignService: &campaignService,
	}

	r.Get("/campaigns", endpoints.HandlerError(handler.ListCampaign))
	r.Get("/campaigns/{id}", endpoints.HandlerError(handler.FindCampaignById))
	r.Post("/campaigns", endpoints.HandlerError(handler.CreateCampaign))
	r.Delete("/campaigns/{id}", endpoints.HandlerError(handler.DeleteCampaign))
	r.Put("/campaigns/{id}", endpoints.HandlerError(handler.UpdateCampaign))
	r.Put("/campaigns/{id}/start", endpoints.HandlerError(handler.StartCampaign))
	r.Put("/campaigns/{id}/cancel", endpoints.HandlerError(handler.CancelCampaign))


	http.ListenAndServe(":3000", r)
}