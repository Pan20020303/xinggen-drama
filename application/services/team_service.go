package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/drama-generator/backend/domain/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrTeamForbidden     = errors.New("team forbidden")
	ErrTeamNotFound      = errors.New("team not found")
	ErrTeamInviteInvalid = errors.New("team invite invalid")
	ErrTeamRoleInvalid   = errors.New("team role invalid")
)

type TeamService struct {
	db *gorm.DB
}

func NewTeamService(db *gorm.DB) *TeamService {
	return &TeamService{db: db}
}

type CreateTeamRequest struct {
	Name      string  `json:"name" binding:"required"`
	AvatarURL *string `json:"avatar_url"`
}

type CreateTeamInviteRequest struct {
	Role       models.TeamRole `json:"role"`
	ExpireDays int             `json:"expire_days"`
}

type JoinTeamRequest struct {
	Code string `json:"code" binding:"required"`
}

type UpdateTeamMemberRoleRequest struct {
	Role models.TeamRole `json:"role" binding:"required"`
}

func (s *TeamService) CreateTeam(userID uint, req *CreateTeamRequest) (*models.Team, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, fmt.Errorf("team name is required")
	}

	var team models.Team
	err := s.db.Transaction(func(tx *gorm.DB) error {
		team = models.Team{
			Name:      name,
			AvatarURL: req.AvatarURL,
			OwnerID:   userID,
		}
		if err := tx.Create(&team).Error; err != nil {
			return err
		}

		member := models.TeamMember{
			TeamID: team.ID,
			UserID: userID,
			Role:   models.TeamRoleOwner,
		}
		return tx.Create(&member).Error
	})
	if err != nil {
		return nil, err
	}

	return s.GetTeam(userID, team.ID)
}

func (s *TeamService) ListTeams(userID uint) ([]models.TeamMember, error) {
	var memberships []models.TeamMember
	err := s.db.Preload("Team").Preload("Team.Owner").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&memberships).Error
	return memberships, err
}

func (s *TeamService) GetTeam(userID uint, teamID uint) (*models.Team, error) {
	if _, err := s.requireMember(userID, teamID); err != nil {
		return nil, err
	}

	var team models.Team
	if err := s.db.Preload("Owner").First(&team, teamID).Error; err != nil {
		return nil, ErrTeamNotFound
	}
	return &team, nil
}

func (s *TeamService) ListMembers(userID uint, teamID uint) ([]models.TeamMember, error) {
	if _, err := s.requireMember(userID, teamID); err != nil {
		return nil, err
	}

	var members []models.TeamMember
	err := s.db.Preload("User").
		Where("team_id = ?", teamID).
		Order("CASE role WHEN 'owner' THEN 1 WHEN 'admin' THEN 2 WHEN 'member' THEN 3 ELSE 4 END, created_at ASC").
		Find(&members).Error
	return members, err
}

func (s *TeamService) CreateInvite(userID uint, teamID uint, req *CreateTeamInviteRequest) (*models.TeamInvite, error) {
	if err := s.requireTeamManager(userID, teamID); err != nil {
		return nil, err
	}

	role := req.Role
	if role == "" {
		role = models.TeamRoleMember
	}
	if !canInviteAs(role) {
		return nil, ErrTeamRoleInvalid
	}

	expireDays := req.ExpireDays
	if expireDays <= 0 {
		expireDays = 7
	}
	if expireDays > 30 {
		expireDays = 30
	}

	invite := &models.TeamInvite{
		TeamID:    teamID,
		Code:      randomInviteCode(),
		Role:      role,
		Status:    models.TeamInviteStatusActive,
		CreatedBy: userID,
		ExpiresAt: time.Now().Add(time.Duration(expireDays) * 24 * time.Hour),
	}
	if err := s.db.Create(invite).Error; err != nil {
		return nil, err
	}
	return invite, nil
}

func (s *TeamService) JoinByInvite(userID uint, code string) (*models.TeamMember, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return nil, ErrTeamInviteInvalid
	}

	var membership models.TeamMember
	err := s.db.Transaction(func(tx *gorm.DB) error {
		var invite models.TeamInvite
		if err := tx.Clauses(lockingClause()).Where("code = ?", code).First(&invite).Error; err != nil {
			return ErrTeamInviteInvalid
		}
		if invite.Status != models.TeamInviteStatusActive || time.Now().After(invite.ExpiresAt) {
			return ErrTeamInviteInvalid
		}

		var existing models.TeamMember
		if err := tx.Where("team_id = ? AND user_id = ?", invite.TeamID, userID).First(&existing).Error; err == nil {
			membership = existing
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		} else {
			membership = models.TeamMember{
				TeamID: invite.TeamID,
				UserID: userID,
				Role:   invite.Role,
			}
			if err := tx.Create(&membership).Error; err != nil {
				return err
			}
		}

		now := time.Now()
		return tx.Model(&invite).Updates(map[string]interface{}{
			"status":  models.TeamInviteStatusUsed,
			"used_by": userID,
			"used_at": now,
		}).Error
	})
	if err != nil {
		return nil, err
	}

	if err := s.db.Preload("Team").Preload("User").First(&membership, membership.ID).Error; err != nil {
		return nil, err
	}
	return &membership, nil
}

func (s *TeamService) UpdateMemberRole(userID uint, teamID uint, memberID uint, role models.TeamRole) (*models.TeamMember, error) {
	manager, err := s.requireMember(userID, teamID)
	if err != nil {
		return nil, err
	}
	if manager.Role != models.TeamRoleOwner && manager.Role != models.TeamRoleAdmin {
		return nil, ErrTeamForbidden
	}
	if !isAssignableRole(role) {
		return nil, ErrTeamRoleInvalid
	}
	if role == models.TeamRoleAdmin && manager.Role != models.TeamRoleOwner {
		return nil, ErrTeamForbidden
	}

	var member models.TeamMember
	if err := s.db.Where("id = ? AND team_id = ?", memberID, teamID).First(&member).Error; err != nil {
		return nil, ErrTeamNotFound
	}
	if member.Role == models.TeamRoleOwner {
		return nil, ErrTeamForbidden
	}

	if err := s.db.Model(&member).Update("role", role).Error; err != nil {
		return nil, err
	}

	if err := s.db.Preload("User").First(&member, member.ID).Error; err != nil {
		return nil, err
	}
	return &member, nil
}

func (s *TeamService) RemoveMember(userID uint, teamID uint, memberID uint) error {
	manager, err := s.requireMember(userID, teamID)
	if err != nil {
		return err
	}

	var member models.TeamMember
	if err := s.db.Where("id = ? AND team_id = ?", memberID, teamID).First(&member).Error; err != nil {
		return ErrTeamNotFound
	}
	if member.Role == models.TeamRoleOwner {
		return ErrTeamForbidden
	}
	if manager.Role != models.TeamRoleOwner && manager.Role != models.TeamRoleAdmin && manager.ID != member.ID {
		return ErrTeamForbidden
	}
	if manager.Role == models.TeamRoleAdmin && member.Role == models.TeamRoleAdmin && manager.ID != member.ID {
		return ErrTeamForbidden
	}

	return s.db.Delete(&member).Error
}

func (s *TeamService) CanUseTeamAssets(userID uint, teamID uint, write bool) error {
	member, err := s.requireMember(userID, teamID)
	if err != nil {
		return err
	}
	if write && member.Role == models.TeamRoleViewer {
		return ErrTeamForbidden
	}
	return nil
}

func (s *TeamService) requireMember(userID uint, teamID uint) (*models.TeamMember, error) {
	var member models.TeamMember
	if err := s.db.Where("team_id = ? AND user_id = ?", teamID, userID).First(&member).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrTeamForbidden
		}
		return nil, err
	}
	return &member, nil
}

func (s *TeamService) requireTeamManager(userID uint, teamID uint) error {
	member, err := s.requireMember(userID, teamID)
	if err != nil {
		return err
	}
	if member.Role != models.TeamRoleOwner && member.Role != models.TeamRoleAdmin {
		return ErrTeamForbidden
	}
	return nil
}

func canInviteAs(role models.TeamRole) bool {
	return role == models.TeamRoleAdmin || role == models.TeamRoleMember || role == models.TeamRoleViewer
}

func isAssignableRole(role models.TeamRole) bool {
	return role == models.TeamRoleAdmin || role == models.TeamRoleMember || role == models.TeamRoleViewer
}

func randomInviteCode() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf)
}

func lockingClause() clause.Expression {
	return clause.Locking{Strength: "UPDATE"}
}
