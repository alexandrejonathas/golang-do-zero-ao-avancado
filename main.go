package main

import (
	"fmt"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
)

func main() {
	fmt.Printf("\n>>> My app <<<\n")

	emails := []string{"alexandrejonathas@gmail.com", "morganamorais25@gmail.com"}

	campaign := campaign.NewCampaign("Teste de campanha", "Isso é apenas um teste de campanha", emails)

	fmt.Println(*campaign)
}