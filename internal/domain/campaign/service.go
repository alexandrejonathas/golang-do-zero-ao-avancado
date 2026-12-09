package campaign

import (
	"fmt"
	"slices"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
)

type Service interface {
	Create(newCampaignDto *contract.NewCampaignDto) (string, error)
	List() ([]Campaign, error)
	FindById(id string) (*Campaign, error)
	Delete(id string) error
	Update(id string, updateCampaignDto *contract.UpdateCampaignDto) error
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

func (s *ServiceImpl) FindById(id string) (*Campaign, error) {
	cp, err := s.Repository.FindById(id)

	if err != nil {
		return nil, fmt.Errorf("find campaign %s: %w", id, err)
	}

	return cp, nil
}

func (s *ServiceImpl) Delete(id string) error {
	err := s.Repository.Delete(id)

	if err != nil {
		return fmt.Errorf("delete campaign %s: %w", id, err)
	}

	return nil
}

func (s *ServiceImpl) Update(id string, updateCampaignDto *contract.UpdateCampaignDto) error {
	cp, err := s.Repository.FindById(id)
	
	if err != nil {
		return fmt.Errorf("find by update campaign %s: %w", id, err)
	}

	cp.Name = updateCampaignDto.Name
	cp.Content = updateCampaignDto.Content

	if len(updateCampaignDto.Emails) > 0 {
		for _, email := range updateCampaignDto.Emails {
			found := slices.ContainsFunc(cp.Contacts, func(c Contact) bool {
				return c.Email == email
			})
			if !found {
				cp.Contacts = append(cp.Contacts, Contact{Email: email})
			}
		}
	}

	err = s.Repository.Update(id, cp)

	if err != nil {
		return fmt.Errorf("update campaign %s: %w", id, err)
	}

	return nil
}