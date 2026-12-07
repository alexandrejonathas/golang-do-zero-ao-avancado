package main

import (
	"errors"
	"net/http"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/database"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

func main() {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	repository := database.CampaignRepository{}
	service := campaign.Service{
		Repository: &repository,
	}

	r.Post("/campaigns", func(w http.ResponseWriter, r *http.Request){
		var newCampaignDto contract.NewCampaignDto
		render.DecodeJSON(r.Body, &newCampaignDto)

		id, err := service.Create(&newCampaignDto)
		if err != nil {
			if errors.Is(err, errs.ErrInternal) {
				render.Status(r, 500)
			} else {
				render.Status(r, 400)
			}
			render.JSON(w, r, map[string]string{"error": err.Error()})
			return
		}

		location := r.Host+r.RequestURI+"/"+id

		w.Header().Set("Location", location)

		render.Status(r, 201)
		render.JSON(w, r, newCampaignDto)
	})

	http.ListenAndServe(":3000", r)
}