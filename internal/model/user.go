package model

type User struct {
	BaseModel
	Username string `json:"username" gorm:"size:64;uniqueIndex;not null"`
	Password string `json:"-" gorm:"size:128;not null"`
	Nickname string `json:"nickname" gorm:"size:64"`
	Email    string `json:"email" gorm:"size:128"`
	Phone    string `json:"phone" gorm:"size:20"`
	Avatar   string `json:"avatar" gorm:"size:255"`
	RoleID   uint   `json:"role_id" gorm:"index"`
	Status   int    `json:"status" gorm:"default:1;comment:1-active 0-disabled"`
	Role     *Role  `json:"role,omitempty" gorm:"foreignKey:RoleID"`
}

func (User) TableName() string {
	return "users"
}
