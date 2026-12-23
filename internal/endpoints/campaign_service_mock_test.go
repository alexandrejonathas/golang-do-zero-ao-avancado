package endpoints_test

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/stretchr/testify/mock"
)

type ServiceMock struct {
	mock.Mock
}

func (s *ServiceMock) Create(newCampaignDto *contract.CreateCampaignRequest, userId string) (*campaign.Campaign, error) {
	args := s.Called(newCampaignDto, userId)
	cp, _ := args.Get(0).(*campaign.Campaign)
	return cp, args.Error(1)
}

func (s *ServiceMock) List() ([]campaign.Campaign, error) {
	args := s.Called()
	return args.Get(0).([]campaign.Campaign), args.Error(1)
}

func (r *ServiceMock) FindById(id string) (*campaign.Campaign, error) {
	args := r.Called(id)
	cp, _ := args.Get(0).(*campaign.Campaign)
	return cp, args.Error(1)
}

func (r *ServiceMock) Delete(id string) error {
	args := r.Called(id)
	return args.Error(0)
}

func (s *ServiceMock) Update(id string, updateCampaignDto *contract.UpdateCampaignRequest, userId string) error {
	args := s.Called(id, updateCampaignDto, userId)
	return args.Error(0)
}

func (s *ServiceMock) Start(id string, userId string) error {
	args := s.Called(id, userId)
	return args.Error(0)
}

func (s *ServiceMock) Cancel(id string, userId string) error {
	args := s.Called(id, userId)
	return args.Error(0)
}

func (s *ServiceMock) FetchCampaignsToBeSent() ([]campaign.Campaign, error) {
	args := s.Called()
	return args.Get(0).([]campaign.Campaign), args.Error(1)
}

func (s *ServiceMock) SendEmail(cp *campaign.Campaign) error {
	args := s.Called(cp)
	return args.Error(0)
}
