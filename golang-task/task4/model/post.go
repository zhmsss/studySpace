package model

import "gorm.io/gorm"

type Post struct {
	gorm.Model
	Title   string `gorm:"not null;size:1000" json:"title"`
	Content string `gorm:"type:text;not null" json:"content"`
	UserId  uint   `gorm:"not null" json:"userId"`
	User    User   `gorm:"foreignKey:UserId" json:"user,omitzero"`

	Comments []Comment `gorm:"foreignKey:PostId" json:"comments,omitzero"`
}
