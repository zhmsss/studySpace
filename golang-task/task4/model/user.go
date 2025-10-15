package model

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username string `gorm:"size:50;not null;unique" json:"userName"`
	Password string `gorm:"not null" json:"-"`
	Email    string `gorm:"not null;unique;size:255" json:"email"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	return u.HashPassword()
}

func (u *User) HashPassword() error {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashPassword)
	return nil
}

func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}
