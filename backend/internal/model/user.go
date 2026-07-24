package model

import (
	"time"
)

// User represents a user account
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"uniqueIndex;not null;size:50" json:"username"`
	PasswordHash string    `gorm:"not null;size:255" json:"-"`
	Role         string    `gorm:"not null;size:20;default:'user'" json:"role"` // 'admin' or 'user'
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Permission represents a fine-grained permission
type Permission struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"uniqueIndex;not null;size:100" json:"code"` // e.g., 'kafka.topic.create'
	Name        string `gorm:"not null;size:100" json:"name"`
	Category    string `gorm:"not null;size:50" json:"category"` // 'kafka', 'elasticsearch', etc.
	Description string `gorm:"type:text" json:"description"`
}

// UserPermission represents the many-to-many relationship between users and permissions
type UserPermission struct {
	ID           uint `gorm:"primaryKey" json:"id"`
	UserID       uint `gorm:"not null;index" json:"user_id"`
	PermissionID uint `gorm:"not null;index" json:"permission_id"`
	User         User       `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Permission   Permission `gorm:"foreignKey:PermissionID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName overrides the table name
func (UserPermission) TableName() string {
	return "user_permissions"
}
