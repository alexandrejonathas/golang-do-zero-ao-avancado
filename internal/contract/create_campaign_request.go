package contract

type CreateCampaignRequest struct {
	Name string `json:"name"`
	Content string `json:"content"`
	Contacts []CreateContactRequest `json:"contacts"`
}