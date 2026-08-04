package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Password  string         `gorm:"size:255;not null" json:"-"` // never expose
	Phone     string         `gorm:"uniqueIndex;size:20" json:"phone"`
	Email     string         `gorm:"uniqueIndex;size:128" json:"email"`
	Nickname  string         `gorm:"size:64" json:"nickname"`
	Avatar    string         `gorm:"size:512" json:"avatar"`
	Gender    int8           `gorm:"default:0" json:"gender"` // 0:unknown 1:male 2:female
	Role      string         `gorm:"size:32;default:user" json:"role"` // user, admin, merchant
	Status    int8           `gorm:"default:1" json:"status"`           // 1:active 0:disabled
	LastLogin *time.Time     `json:"last_login,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "user"
}

// Address model
type Address struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       uint           `gorm:"index;not null" json:"user_id"`
	ReceiverName string         `gorm:"size:64;not null" json:"receiver_name"`
	Phone        string         `gorm:"size:20;not null" json:"phone"`
	Province     string         `gorm:"size:64;not null" json:"province"`
	City         string         `gorm:"size:64;not null" json:"city"`
	District     string         `gorm:"size:64;not null" json:"district"`
	Detail       string         `gorm:"size:255;not null" json:"detail"`
	IsDefault    bool           `gorm:"default:false" json:"is_default"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Address) TableName() string {
	return "address"
}
