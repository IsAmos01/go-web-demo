package model

import "gorm.io/datatypes"

type RolePermission struct {
	Resource string `json:"resource"`
	Action   string `json:"action"`
}

type Role struct {
	BaseModel
	Name        string                              `json:"name" gorm:"size:64;uniqueIndex;not null"`
	Description string                              `json:"description" gorm:"size:255"`
	Permissions datatypes.JSONSlice[RolePermission] `json:"permissions" gorm:"type:json"`
}

func (Role) TableName() string {
	return "roles"
}
