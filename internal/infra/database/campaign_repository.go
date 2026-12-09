package database

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
)

type CampaignRepository struct {
	Campaigns []campaign.Campaign
}

func (c *CampaignRepository) Save(newCampaign *campaign.Campaign) error {
	c.Campaigns = append(c.Campaigns, *newCampaign)
	return nil
}

func (c *CampaignRepository) List() ([]campaign.Campaign, error) {
	return c.Campaigns, nil
}

func (c *CampaignRepository) FindById(id string) (*campaign.Campaign, error) {
	for _, cp := range c.Campaigns {
		if cp.ID == id {
			return &cp, nil
		}
	}

	return nil, campaign.ErrNotFound
}