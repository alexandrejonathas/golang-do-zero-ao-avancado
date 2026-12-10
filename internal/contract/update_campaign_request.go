package contract

type UpdateCampaignRequest struct {
	Name string `json:"name"`
	Content string `json:"content"`
	Contacts []UpdateContactRequest `json:"contacts"`
}