package campaign

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
)

type Service interface {
	Create(newCampaignDto *contract.NewCampaignDto) (string, error)
	List() ([]Campaign, error)
}

type ServiceImpl struct {
	Repository Repository
}

func (s *ServiceImpl) Create(newCampaignDto *contract.NewCampaignDto) (string, error) {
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
		return "", errs.ErrInternal
	}

	return campaign.ID, nil
}

func (s *ServiceImpl) List() ([]Campaign, error) {
	list, err := s.Repository.List()

	if err != nil {
		return nil, errs.ErrInternal
	}

	return list, nil
}