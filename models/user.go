package models

type User struct {
	ID       uint `gorm:"primary_key" json:"id"`
	Username uint `json:"username"`
	Email    uint `json:"email"`
	Password uint `json:"password"`
}
