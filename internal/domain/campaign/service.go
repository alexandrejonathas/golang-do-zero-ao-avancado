package campaign

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
)

type Service struct {
	Repository Repository
}

func (s Service) Create(newCampaignDto *contract.NewCampignDto) (string, error) {
	campaign, err := NewCampaign(
		newCampaignDto.Name,
		newCampaignDto.Content,
		newCampaignDto.Emails,
	)

	if err != nil {
		return "", err
	}

	err = s.Repository.Save(campaign)

	if err != nil {
		return "", err
	}

	return campaign.ID, nil
}