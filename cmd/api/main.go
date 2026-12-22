package main

import (
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/endpoints"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/database"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/mail"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	db := database.PostgresConnection()
	
	campaignService := campaign.ServiceImpl{
		Repository: &database.CampaignRepository{
			DB: db,
		},
		SendMail: mail.SendMail,
	}

	handler := endpoints.Handler{
		CampaignService: &campaignService,
	}

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request){
		w.Write([]byte("pong"))
	})

	r.Route("/campaigns", func(r chi.Router){
		r.Use(endpoints.Auth)

		r.Get("/", endpoints.HandlerError(handler.ListCampaign))
		r.Get("/{id}", endpoints.HandlerError(handler.FindCampaignById))
		r.Post("/", endpoints.HandlerError(handler.CreateCampaign))
		r.Delete("/{id}", endpoints.HandlerError(handler.DeleteCampaign))
		r.Put("/{id}", endpoints.HandlerError(handler.UpdateCampaign))
		r.Put("/{id}/start", endpoints.HandlerError(handler.StartCampaign))
		r.Put("/{id}/cancel", endpoints.HandlerError(handler.CancelCampaign))
	})



	http.ListenAndServe(":3000", r)
}