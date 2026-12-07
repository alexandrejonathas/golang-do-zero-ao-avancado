package endpoints

import "github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"

type Handler struct {
	CampaignService campaign.Service
}