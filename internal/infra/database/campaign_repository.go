package database

import (
	"errors"
	"time"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
	"gorm.io/gorm"
)

type CampaignRepository struct {
	DB *gorm.DB
}

func (r *CampaignRepository) Save(c *campaign.Campaign) error {
	return r.DB.Create(c).Error
}

func (r *CampaignRepository) List() ([]campaign.Campaign, error) {
	campaigns := make([]campaign.Campaign, 0)
	result := r.DB.Preload("Contacts").Find(&campaigns)

	if result.Error != nil {
		return nil, result.Error
	}

	return campaigns, nil
}

func (r *CampaignRepository) FindById(id string) (*campaign.Campaign, error) {
	var cp campaign.Campaign
	err := r.DB.
		Preload("Contacts").
		First(&cp, "id = ?", id).Error

	if errors.Is(err, gorm.ErrRecordNotFound){
		return nil, campaign.ErrNotFound
	}
	
	if err != nil {
		return nil, err
	}

	return &cp, nil
}

func (r *CampaignRepository) Delete(id string) error {
	result := r.DB.
		Preload("Contacts").
		Delete(&campaign.Campaign{}, "id = ?", id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrForeignKeyViolated) {
			return errs.ErrForeignKeyViolated
		}
		return result.Error
	}

	if result.RowsAffected == 0 {
		return campaign.ErrNotFound
	}

	return nil
}

func (r *CampaignRepository) Update(id string, c *campaign.Campaign) error {
	result := r.DB.
		Model(&c).
		Where("id = ?", id).
		Updates(c)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return campaign.ErrNotFound
	}

	return nil
}

func (r *CampaignRepository) FetchCampaignsToBeSent() ([]campaign.Campaign, error) {
	campaigns := make([]campaign.Campaign, 0)
	cutoff := time.Now().Add(-5 * time.Minute)
	result := r.DB.Preload("Contacts").
		Where("status=? AND (updated_at IS NULL OR updated_at <= ?)", campaign.StatusStarted, cutoff).
		Find(&campaigns)

	if result.Error != nil {
		return nil, result.Error
	}

	return campaigns, nil
}