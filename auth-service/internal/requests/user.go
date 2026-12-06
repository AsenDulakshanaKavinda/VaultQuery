package requests

type UpdateProfileRequest struct {
	Name         *string `json:"name"`
	Organization *string `json:"organization"`
	Title        *string `json:"title"`
	Location     *string `json:"location"`
}

type UpdateUserStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=pending active disabled"`
}

type UpdateUserRequest struct {
	Name         *string `json:"name"`
	Organization *string `json:"organization"`
	Title        *string `json:"title"`
	Location     *string `json:"location"`
	Role         *string `json:"role" binding:"omitempty,oneof=employee admin"`
}
