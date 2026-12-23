package campaign_test

import (
	"github.com/alexandrejonathas/golang-do-zero-ao-avancado/internal/domain/campaign"
	"github.com/stretchr/testify/mock"
)

// Cria uma struct para representar o mock do repository
type RepositoryMock struct {
	mock.Mock
}

// Implementa o metodo da interface para poder realizar o mock
func (r *RepositoryMock) Save(campaign *campaign.Campaign) error {
	args := r.Called(campaign)
	return args.Error(0)
}

func (r *RepositoryMock) List() ([]campaign.Campaign, error) {
	args := r.Called()
	campaigns, _ := args.Get(0).([]campaign.Campaign)
	return campaigns, args.Error(1)
}

func (r *RepositoryMock) FindById(id string) (*campaign.Campaign, error) {
	args := r.Called(id)
	cp, _ := args.Get(0).(*campaign.Campaign)
	return cp, args.Error(1)
}

func (r *RepositoryMock) Delete(id string) error {
	args := r.Called(id)
	return args.Error(0)
}

func (r *RepositoryMock) Update(id string, cp *campaign.Campaign) error {
	args := r.Called(id)
	return args.Error(0)
}

func (r *RepositoryMock) FetchCampaignsToBeSent() ([]campaign.Campaign, error){
	args := r.Called()
	campaigns, _ := args.Get(0).([]campaign.Campaign)
	return campaigns, args.Error(1)
}