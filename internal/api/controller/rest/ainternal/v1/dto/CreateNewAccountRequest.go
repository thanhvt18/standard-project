package dto

type (
	CreateNewAccountRequest struct {
		Name  string `json:"name" validate:"required"`
		Phone string `json:"phone" validate:"gte=1"`
	}
)
