package model

import "gorm.io/gorm"

type Comment struct {
	gorm.Model

	Content string `gorm:"not null" json:"content"`
	UserId  uint   `gorm:"not null" json:"userId"`
	User    User   `gorm:"foreignKey:UserId" json:"user,omitzero"`

	PostId uint `gorm:"not null" json:"postId"`
	Post   Post `gorm:"foreignKey:PostId" json:"post,omitzero"`
}
