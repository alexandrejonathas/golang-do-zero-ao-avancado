package endpoints

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
)

func ToCampaignResponse(c *campaign.Campaign) contract.CampaignResponse {
	emails := make([]string, 0, len(c.Contacts))

	for _, contact := range c.Contacts {
		emails = append(emails, contact.Email)
	}

	
	return contract.CampaignResponse{
		ID: c.ID,
		Name: c.Name,
		Content: c.Content,
		Emails: emails,
		Status: string(c.Status),
	}
}

func ToListCampaignResponse(campaigns []campaign.Campaign) []contract.CampaignResponse {
	list := make([]contract.CampaignResponse, 0, len(campaigns))

	for _, c := range campaigns {
		list = append(list, ToCampaignResponse(&c))
	}

	return list
}