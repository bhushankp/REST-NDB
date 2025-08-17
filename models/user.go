package models

type User struct {
	Id    int    `json:"id"`
	Name  string `json:"name" validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
	Phone string `json:"phone" validate:"required,phone"`
	PAN   string `json:"pan" validate:"required,pan"`
}
