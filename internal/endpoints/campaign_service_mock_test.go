package endpoints_test

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/contract"
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/stretchr/testify/mock"
)

type ServiceMock struct {
	mock.Mock
}

func (s *ServiceMock) Create(newCampaignDto *contract.NewCampaignDto) (string, error) {
	args := s.Called(newCampaignDto)
	return args.String(0), args.Error(1)
}

func (s *ServiceMock) List() ([]campaign.Campaign, error) {
	args := s.Called()
	return args.Get(0).([]campaign.Campaign), args.Error(1)
}

func (r *ServiceMock) FindById(id string) (*campaign.Campaign, error) {
	args := r.Called(id)
	cp, _:= args.Get(0).(*campaign.Campaign)
	return cp, args.Error(1)
}

func (r *ServiceMock) Delete(id string) error {
	args := r.Called(id)
	return args.Error(0)
}

func (s *ServiceMock) Update(id string, updateCampaignDto *contract.UpdateCampaignDto) error {
	args := s.Called(id, updateCampaignDto)
	return args.Error(0)
}
