package models

import "time"

type TeamRole string

const (
	TeamRoleOwner  TeamRole = "owner"
	TeamRoleAdmin  TeamRole = "admin"
	TeamRoleMember TeamRole = "member"
	TeamRoleViewer TeamRole = "viewer"
)

type TeamInviteStatus string

const (
	TeamInviteStatusActive  TeamInviteStatus = "active"
	TeamInviteStatusUsed    TeamInviteStatus = "used"
	TeamInviteStatusRevoked TeamInviteStatus = "revoked"
)

type Team struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Name      string    `gorm:"type:varchar(120);not null" json:"name"`
	AvatarURL *string   `gorm:"type:varchar(1000)" json:"avatar_url,omitempty"`
	OwnerID   uint      `gorm:"not null;index" json:"owner_id"`
	Owner     *User     `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`
}

func (Team) TableName() string {
	return "teams"
}

type TeamMember struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	TeamID    uint      `gorm:"not null;uniqueIndex:idx_team_member_user" json:"team_id"`
	Team      *Team     `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_team_member_user;index" json:"user_id"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Role      TeamRole  `gorm:"type:varchar(20);not null;default:'member'" json:"role"`
	CreatedAt time.Time `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"not null;autoUpdateTime" json:"updated_at"`
}

func (TeamMember) TableName() string {
	return "team_members"
}

type TeamInvite struct {
	ID        uint             `gorm:"primaryKey;autoIncrement" json:"id"`
	TeamID    uint             `gorm:"not null;index" json:"team_id"`
	Team      *Team            `gorm:"foreignKey:TeamID" json:"team,omitempty"`
	Code      string           `gorm:"type:varchar(64);not null;uniqueIndex" json:"code"`
	Role      TeamRole         `gorm:"type:varchar(20);not null;default:'member'" json:"role"`
	Status    TeamInviteStatus `gorm:"type:varchar(20);not null;default:'active';index" json:"status"`
	CreatedBy uint             `gorm:"not null;index" json:"created_by"`
	UsedBy    *uint            `gorm:"index" json:"used_by,omitempty"`
	UsedAt    *time.Time       `json:"used_at,omitempty"`
	ExpiresAt time.Time        `gorm:"not null;index" json:"expires_at"`
	CreatedAt time.Time        `gorm:"not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time        `gorm:"not null;autoUpdateTime" json:"updated_at"`
}

func (TeamInvite) TableName() string {
	return "team_invites"
}
