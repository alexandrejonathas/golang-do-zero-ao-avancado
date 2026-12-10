package contract

type CampaignResponse struct {
	ID string `json:"id"`
	Name string `json:"name"`
	Content string `json:"content"`
	Emails []string `json:"emails"`
	Status string `json:"status"`
}