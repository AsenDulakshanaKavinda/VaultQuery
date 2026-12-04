package domain

type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	Name         string `json:"name"`
	PasswordHash string `json:"password_hash"`
	Status       string `json:"status"` // pending | active | disabled
	Role         string `json:"role"`   // employee | admin
	Groups       string `json:"groups"`
	Title        string `json:"title"` // grp_account_managers
	Location     string `json:"location"`
	Organization string `json:"organization"`
	CreatedAt    string `json:"created_at"`
}

