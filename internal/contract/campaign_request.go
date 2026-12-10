package contract

type CampaignRequest struct {
	Name string `json:"name"`
	Content string `json:"content"`
	Emails []string `json:"emails"`
}