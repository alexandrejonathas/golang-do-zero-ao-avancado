package contract

type CampaignResponse struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Content string `json:"content"`
	Contacts []ContactResponse `json:"contacts"`
	Status string `json:"status"`
}