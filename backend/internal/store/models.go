package store

import "time"

// The *Record structs are GORM models. They map onto the Postgres tables that
// previously existed as hand-written SQL migrations.

type PermissionRecord struct {
	Code        string `gorm:"type:text;primaryKey"`
	Description string `gorm:"type:text;not null"`
	CreatedAt   time.Time
}

func (PermissionRecord) TableName() string { return "permissions" }

type RoleRecord struct {
	ID          string             `gorm:"type:uuid;primaryKey"`
	Name        string             `gorm:"type:text;not null"`
	Slug        string             `gorm:"type:citext;not null;unique"`
	Description string             `gorm:"type:text;not null"`
	IsSystem    bool               `gorm:"not null"`
	Permissions []PermissionRecord `gorm:"many2many:role_permissions;foreignKey:ID;joinForeignKey:role_id;References:Code;joinReferences:permission_code"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (RoleRecord) TableName() string { return "roles" }

type UserRecord struct {
	ID                 string             `gorm:"type:uuid;primaryKey"`
	Email              string             `gorm:"type:citext;not null;unique"`
	Name               string             `gorm:"type:text;not null"`
	PasswordHash       string             `gorm:"column:password_hash;type:text;not null"`
	RoleID             string             `gorm:"column:role_id;type:uuid;not null;index"`
	Role               RoleRecord         `gorm:"foreignKey:RoleID;references:ID;constraint:OnDelete:RESTRICT"`
	IsActive           bool               `gorm:"column:is_active;not null;index"`
	MustChangePassword bool               `gorm:"column:must_change_password;not null;default:false"`
	DirectPermissions  []PermissionRecord `gorm:"many2many:user_permissions;foreignKey:ID;joinForeignKey:user_id;References:Code;joinReferences:permission_code"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (UserRecord) TableName() string { return "users" }

type PasswordResetOTPRecord struct {
	ID        string     `gorm:"type:uuid;primaryKey"`
	UserID    string     `gorm:"column:user_id;type:uuid;not null;index"`
	User      UserRecord `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE"`
	CodeHash  string     `gorm:"column:code_hash;type:text;not null"`
	ExpiresAt time.Time  `gorm:"column:expires_at;not null;index"`
	Attempts  int        `gorm:"not null;default:0"`
	CreatedAt time.Time
}

func (PasswordResetOTPRecord) TableName() string { return "password_reset_otps" }
