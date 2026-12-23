package main

import (
	"fmt"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/database"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/infra/mail"
)

func main() {
	fmt.Println("worker is runing")

	db := database.PostgresConnection()
	repository := database.CampaignRepository{
		DB: db,
	}

	service := campaign.ServiceImpl{
		Repository: &repository,
		SendMail: mail.SendMail,
	}

	for {
		campaigns, _ := service.FetchCampaignsToBeSent()
	
		for _, cp := range campaigns {
			fmt.Printf("%s - campaign: %s", time.Now().Local().String(), cp)

			if err := service.SendEmail(&cp); err != nil {
				fmt.Println("error sent email:", err)
			}
		}

		time.Sleep(5 * time.Minute)
	}

}