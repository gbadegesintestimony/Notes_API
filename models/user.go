package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	FirstName   string    `gorm:"size:100; notnull" json:"first_name"`
	LastName    string    `gorm:"size:100; notnull" json:"last_name"`
	Name        string    `gorm:"name"`
	Email       string    `gorm:"size:100; unique; notnull" json:"email"`
	Password    string    `gorm:"size:255; notnull" json:"-"`
	Notes       []Note    `json:"notes,omitempty"`
	ResetOTP    string    `json:"-"` // for password resets
	ResetExpiry time.Time `json:"-"` // OTP expiry time
}

type DetailedUserResponse struct {
	ID            uint   `json:"id"`
	Email         string `json:"email"`
	Username      string `json:"username,omitempty"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	CreatedAt     string `json:"created_at"`
	EmailVerified bool   `json:"email_verified"`
}

type AuthData struct {
	User  DetailedUserResponse `json:"user"`
	Token string               `json:"token"`
}

type SuccessResponse struct {
	Success struct {
		Status  int         `json:"status"`
		Message string      `json:"message"`
		Data    interface{} `json:"data"`
	} `json:"success"`
}
