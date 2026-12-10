package endpoints

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
)

func ToCampaignResponse(c *campaign.Campaign) contract.CampaignResponse {
	return contract.CampaignResponse{
		ID: c.ID,
		Name: c.Name,
		Content: c.Content,
		Contacts: ToListContactResponse(c.Contacts),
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

func ToContactResponse(c *campaign.Contact) contract.ContactResponse {
	return contract.ContactResponse{
		ID: c.ID,
		Email: c.Email,
	}
}

func ToListContactResponse(contacts []campaign.Contact) []contract.ContactResponse {
	list := make([]contract.ContactResponse, 0, len(contacts))

	for _, c := range contacts {
		list = append(list, ToContactResponse(&c))
	}

	return list
}