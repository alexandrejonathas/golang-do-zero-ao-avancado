package campaign

import (
	"fmt"

	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/errs"
)

type Service interface {
	Create(newCampaignDto *contract.CreateCampaignRequest, userId string) (*Campaign, error)
	List() ([]Campaign, error)
	FindById(id string) (*Campaign, error)
	Delete(id string) error
	Update(id string, updateCampaignDto *contract.UpdateCampaignRequest, userId string) error
	Start(id string, userId string) error
	Cancel(id string, userId string) error
	FetchCampaignsToBeSent() ([]Campaign, error)
	SendEmail(cp *Campaign) error
}

type ServiceImpl struct {
	Repository Repository
	SendMail func(campaign *Campaign) error
}

func (s *ServiceImpl) Create(campaignRequest *contract.CreateCampaignRequest, userId string) (*Campaign, error) {
	// TODO fix arg userID
	campaign, err := NewCampaign(
		campaignRequest.Name,
		campaignRequest.Content,
		campaignRequest.Contacts,
		userId,
	)

	if err != nil {
		return nil, err
	}

	err = s.Repository.Save(campaign)

	if err != nil {
		return nil, errs.ErrInternal
	}

	return campaign, nil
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
		//return fmt.Errorf("delete campaign %s: %w", id, err)
		return err
	}

	return nil
}

func (s *ServiceImpl) Update(id string, campaignRequest *contract.UpdateCampaignRequest, userId string) error {
	cp, err := s.Repository.FindById(id)

	if err != nil {
		return err
	}

	// Altera dados do objeto
	if err := cp.Update(campaignRequest.Name, campaignRequest.Content, campaignRequest.Contacts, userId); err != nil {
		return err
	}

	// Salva as alterações no banco de dados
	if err := s.Repository.Update(id, cp); err != nil {
		return err
	}

	return nil
}

func (s *ServiceImpl) Start(id string, userId string) error {
	cp, err := s.Repository.FindById(id)

	if err != nil {
		return err
	}

	if err := cp.Start(userId); err != nil {
		return err
	}

	if err := s.Repository.Update(id, cp); err != nil {
		return err
	}

	go s.SendEmail(cp)

	return nil
}

func (s *ServiceImpl) Cancel(id string, userId string) error {
	cp, err := s.Repository.FindById(id)

	if err != nil {
		return err
	}

	// Altera dados do objeto
	if err := cp.Cancel(userId); err != nil {
		return err
	}

	// Salva as alterações no banco de dados
	if err := s.Repository.Update(id, cp); err != nil {
		return err
	}

	return nil
}

func (s *ServiceImpl) FetchCampaignsToBeSent() ([]Campaign, error) {
	list, err := s.Repository.FetchCampaignsToBeSent()

	if err != nil {
		return nil, errs.ErrInternal
	}

	return list, nil
}


func (s *ServiceImpl) SendEmail(cp *Campaign) error {
	if err := s.SendMail(cp); err != nil {
		fmt.Println("error send email:", cp)
		return err
	} else {
		cp.Done()
	}
	if err := s.Repository.Update(cp.ID, cp); err != nil {
		return err
	}
	return nil
}