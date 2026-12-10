package contract

type UpdateContactRequest struct {
	ID string `json:"id"`
	Email string `json:"email"`
}