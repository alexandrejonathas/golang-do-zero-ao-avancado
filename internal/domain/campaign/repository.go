package campaign

type Repository interface {
	Save(campaign *Campaign) error
	List()([]Campaign, error)
	FindById(id string) (*Campaign, error)
	Delete(id string) error
	Update(id string, campaign *Campaign) error
	FetchCampaignsToBeSent() ([]Campaign, error)
}