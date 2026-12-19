package models

type User struct {
	ID       uint   `gorm:"primary_key" json:"id"`
	Username string `grom:"type:varchar(255)" json:"username"`
	Email    string `grom:"type:varchar(255)" json:"email"`
	Password string `grom:"type:varchar(255)" json:"password"`
}
