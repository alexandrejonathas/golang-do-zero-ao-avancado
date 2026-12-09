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

func (c *CampaignRepository) Delete(id string) error {
	indexFound := -1

	for index, cp := range c.Campaigns {
		if cp.ID == id {
			indexFound = index
		}
	}

	if indexFound >= 0 {
		c.Campaigns = append(c.Campaigns[:indexFound], c.Campaigns[indexFound+1:]...)
	} else {
		return campaign.ErrNotFound
	}

	return nil
}

func (c *CampaignRepository) Update(id string, updateCampaign *campaign.Campaign) error {
	indexFound := -1

	for index, cp := range c.Campaigns {
		if cp.ID == id {
			indexFound = index
		}
	}

	if indexFound >= 0 {
		c.Campaigns[indexFound] = *updateCampaign
	} else {
		return campaign.ErrNotFound
	}

	return nil
}