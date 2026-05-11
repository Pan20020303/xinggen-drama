package services

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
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
	ErrTeamNameInvalid   = errors.New("team display name invalid")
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

type UpdateTeamMemberDisplayNameRequest struct {
	DisplayName string `json:"display_name" binding:"omitempty,max=80"`
}

type TeamUsageSummary struct {
	TodayCalls   int64 `json:"today_calls"`
	TodayTokens  int64 `json:"today_tokens"`
	MonthTokens  int64 `json:"month_tokens"`
	MonthCredits int64 `json:"month_credits"`
	AssetCount   int64 `json:"asset_count"`
}

type TeamMemberAnalytics struct {
	Member       models.TeamMember `json:"member"`
	TodayCalls   int64             `json:"today_calls"`
	MonthCalls   int64             `json:"month_calls"`
	MonthTokens  int64             `json:"month_tokens"`
	MonthCredits int64             `json:"month_credits"`
	AssetCount   int64             `json:"asset_count"`
	RecentModel  string            `json:"recent_model"`
	LastActiveAt *time.Time        `json:"last_active_at,omitempty"`
	ModelUsage   []TeamModelUsage  `json:"model_usage"`
}

type TeamModelUsage struct {
	ServiceType          string  `json:"service_type"`
	Model                string  `json:"model"`
	Calls                int64   `json:"calls"`
	Tokens               int64   `json:"tokens"`
	Credits              int64   `json:"credits"`
	TokenPricePerMillion float64 `json:"token_price_per_million"`
}

type TeamUsageLogFilters struct {
	MemberID    *uint
	ServiceType string
	Page        int
	PageSize    int
}

type TeamUsageLog struct {
	ID              string       `json:"id"`
	UserID          uint         `json:"user_id"`
	User            *models.User `json:"user,omitempty"`
	ResourceType    string       `json:"resource_type"`
	ResourceID      uint         `json:"resource_id,omitempty"`
	Provider        string       `json:"provider,omitempty"`
	Model           string       `json:"model,omitempty"`
	Prompt          string       `json:"prompt,omitempty"`
	Status          string       `json:"status,omitempty"`
	Tokens          int          `json:"tokens,omitempty"`
	Credits         int          `json:"credits,omitempty"`
	ReferenceID     string       `json:"reference_id,omitempty"`
	ResultURL       string       `json:"result_url,omitempty"`
	ResultLocalPath string       `json:"result_local_path,omitempty"`
	ThumbnailURL    string       `json:"thumbnail_url,omitempty"`
	ErrorMsg        string       `json:"error_msg,omitempty"`
	CompletedAt     *time.Time   `json:"completed_at,omitempty"`
	CreatedAt       time.Time    `json:"created_at"`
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
		if (invite.Status != models.TeamInviteStatusActive && invite.Status != models.TeamInviteStatusUsed) || time.Now().After(invite.ExpiresAt) {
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

		// 邀请链接在过期前允许多人加入，避免第一个成员使用后其他成员再打开就失效。
		now := time.Now()
		return tx.Model(&invite).Updates(map[string]interface{}{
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

func (s *TeamService) UpdateMemberDisplayName(userID uint, teamID uint, memberID uint, displayName string) (*models.TeamMember, error) {
	if err := s.requireTeamManager(userID, teamID); err != nil {
		return nil, err
	}

	var member models.TeamMember
	if err := s.db.Where("id = ? AND team_id = ?", memberID, teamID).First(&member).Error; err != nil {
		return nil, ErrTeamNotFound
	}

	name := strings.TrimSpace(displayName)
	if len([]rune(name)) > 40 {
		return nil, ErrTeamNameInvalid
	}

	if err := s.db.Model(&models.User{}).Where("id = ?", member.UserID).Update("display_name", name).Error; err != nil {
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

func (s *TeamService) GetAnalyticsSummary(userID uint, teamID uint) (*TeamUsageSummary, error) {
	memberIDs, _, err := s.teamMemberUserIDs(userID, teamID)
	if err != nil {
		return nil, err
	}

	todayStart, monthStart := dayAndMonthStart()
	todayCalls, err := s.countGenerationCalls(memberIDs, todayStart)
	if err != nil {
		return nil, err
	}
	todayTokens, err := s.sumTransactionTokens(memberIDs, todayStart)
	if err != nil {
		return nil, err
	}
	monthTokens, err := s.sumTransactionTokens(memberIDs, monthStart)
	if err != nil {
		return nil, err
	}
	monthCredits, err := s.sumConsumedCredits(memberIDs, monthStart)
	if err != nil {
		return nil, err
	}

	var assetCount int64
	if err := s.db.Model(&models.Asset{}).Where("user_id IN ?", memberIDs).Count(&assetCount).Error; err != nil {
		return nil, err
	}

	return &TeamUsageSummary{
		TodayCalls:   todayCalls,
		TodayTokens:  todayTokens,
		MonthTokens:  monthTokens,
		MonthCredits: monthCredits,
		AssetCount:   assetCount,
	}, nil
}

func (s *TeamService) ListMemberAnalytics(userID uint, teamID uint) ([]TeamMemberAnalytics, error) {
	_, members, err := s.teamMemberUserIDs(userID, teamID)
	if err != nil {
		return nil, err
	}

	todayStart, monthStart := dayAndMonthStart()
	items := make([]TeamMemberAnalytics, 0, len(members))
	for _, member := range members {
		ids := []uint{member.UserID}
		todayCalls, err := s.countGenerationCalls(ids, todayStart)
		if err != nil {
			return nil, err
		}
		monthCalls, err := s.countGenerationCalls(ids, monthStart)
		if err != nil {
			return nil, err
		}
		monthTokens, err := s.sumTransactionTokens(ids, monthStart)
		if err != nil {
			return nil, err
		}
		monthCredits, err := s.sumConsumedCredits(ids, monthStart)
		if err != nil {
			return nil, err
		}

		var assetCount int64
		if err := s.db.Model(&models.Asset{}).Where("user_id = ?", member.UserID).Count(&assetCount).Error; err != nil {
			return nil, err
		}
		recentModel, lastActiveAt, err := s.latestModelActivity(member.UserID)
		if err != nil {
			return nil, err
		}
		modelUsage, err := s.memberModelUsage(member.UserID, monthStart)
		if err != nil {
			return nil, err
		}

		items = append(items, TeamMemberAnalytics{
			Member:       member,
			TodayCalls:   todayCalls,
			MonthCalls:   monthCalls,
			MonthTokens:  monthTokens,
			MonthCredits: monthCredits,
			AssetCount:   assetCount,
			RecentModel:  recentModel,
			LastActiveAt: lastActiveAt,
			ModelUsage:   modelUsage,
		})
	}
	return items, nil
}

func (s *TeamService) ListUsageLogs(userID uint, teamID uint, filters TeamUsageLogFilters) ([]TeamUsageLog, int64, error) {
	memberIDs, members, err := s.teamMemberUserIDs(userID, teamID)
	if err != nil {
		return nil, 0, err
	}
	if filters.MemberID != nil {
		selectedUserID, ok := memberUserIDByMembershipID(members, *filters.MemberID)
		if !ok {
			return nil, 0, ErrTeamNotFound
		}
		memberIDs = []uint{selectedUserID}
	}

	userByID := memberUserMap(members)
	refIDs := make([]string, 0)
	logs := make([]TeamUsageLog, 0, 120)
	serviceType := strings.TrimSpace(filters.ServiceType)

	if serviceType == "" || serviceType == "image" {
		var images []models.ImageGeneration
		if err := s.db.Where("user_id IN ?", memberIDs).Order("created_at DESC").Limit(120).Find(&images).Error; err != nil {
			return nil, 0, err
		}
		for _, item := range images {
			ref := derefString(item.BillingRefID)
			if ref != "" {
				refIDs = append(refIDs, ref)
			}
			logs = append(logs, TeamUsageLog{
				ID:              fmt.Sprintf("image-%d", item.ID),
				UserID:          item.UserID,
				User:            userByID[item.UserID],
				ResourceType:    "image",
				ResourceID:      item.ID,
				Provider:        item.Provider,
				Model:           item.Model,
				Prompt:          item.Prompt,
				Status:          string(item.Status),
				ReferenceID:     ref,
				ResultURL:       derefString(item.ImageURL),
				ResultLocalPath: derefString(item.LocalPath),
				ThumbnailURL:    derefString(item.LocalPath),
				ErrorMsg:        derefString(item.ErrorMsg),
				CompletedAt:     item.CompletedAt,
				CreatedAt:       item.CreatedAt,
			})
		}
	}

	if serviceType == "" || serviceType == "video" {
		var videos []models.VideoGeneration
		if err := s.db.Where("user_id IN ?", memberIDs).Order("created_at DESC").Limit(120).Find(&videos).Error; err != nil {
			return nil, 0, err
		}
		for _, item := range videos {
			ref := derefString(item.BillingRefID)
			if ref != "" {
				refIDs = append(refIDs, ref)
			}
			logs = append(logs, TeamUsageLog{
				ID:              fmt.Sprintf("video-%d", item.ID),
				UserID:          item.UserID,
				User:            userByID[item.UserID],
				ResourceType:    "video",
				ResourceID:      item.ID,
				Provider:        item.Provider,
				Model:           item.Model,
				Prompt:          item.Prompt,
				Status:          string(item.Status),
				ReferenceID:     ref,
				ResultURL:       derefString(item.VideoURL),
				ResultLocalPath: derefString(item.LocalPath),
				ThumbnailURL:    firstNonEmpty(derefString(item.FirstFrameURL), derefString(item.ImageURL), derefString(item.LocalPath)),
				ErrorMsg:        derefString(item.ErrorMsg),
				CompletedAt:     item.CompletedAt,
				CreatedAt:       item.CreatedAt,
			})
		}
	}

	if serviceType == "" || serviceType == "text" {
		var txns []models.CreditTransaction
		if err := s.db.Where("user_id IN ? AND service_type = ?", memberIDs, "text").Order("created_at DESC").Limit(120).Find(&txns).Error; err != nil {
			return nil, 0, err
		}
		for _, txn := range txns {
			logs = append(logs, TeamUsageLog{
				ID:           fmt.Sprintf("text-%d", txn.ID),
				UserID:       txn.UserID,
				User:         userByID[txn.UserID],
				ResourceType: "text",
				Model:        derefString(txn.Model),
				Prompt:       derefString(txn.Description),
				Status:       "completed",
				Tokens:       derefInt(txn.TotalTokens),
				Credits:      consumedAmount(txn.Amount),
				ReferenceID:  derefString(txn.ReferenceID),
				CreatedAt:    txn.CreatedAt,
			})
		}
	}

	usageByRef, err := s.usageByBillingRefs(refIDs)
	if err != nil {
		return nil, 0, err
	}
	for i := range logs {
		if logs[i].ReferenceID == "" {
			continue
		}
		if usage, ok := usageByRef[logs[i].ReferenceID]; ok {
			logs[i].Tokens = usage.Tokens
			logs[i].Credits = usage.Credits
		}
	}

	sort.Slice(logs, func(i, j int) bool {
		return logs[i].CreatedAt.After(logs[j].CreatedAt)
	})

	page, pageSize := normalizePagination(filters.Page, filters.PageSize)
	total := int64(len(logs))
	start := (page - 1) * pageSize
	if start >= len(logs) {
		return []TeamUsageLog{}, total, nil
	}
	end := start + pageSize
	if end > len(logs) {
		end = len(logs)
	}
	return logs[start:end], total, nil
}

func (s *TeamService) ListMemberAssets(userID uint, teamID uint, memberID uint, assetType string, page int, pageSize int) ([]models.Asset, int64, error) {
	if err := s.requireTeamManager(userID, teamID); err != nil {
		return nil, 0, err
	}

	var member models.TeamMember
	if err := s.db.Where("id = ? AND team_id = ?", memberID, teamID).First(&member).Error; err != nil {
		return nil, 0, ErrTeamNotFound
	}

	page, pageSize = normalizePagination(page, pageSize)
	query := s.db.Model(&models.Asset{}).Where("user_id = ?", member.UserID)
	if strings.TrimSpace(assetType) != "" {
		query = query.Where("type = ?", strings.TrimSpace(assetType))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var assets []models.Asset
	if err := query.Order("created_at DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&assets).Error; err != nil {
		return nil, 0, err
	}
	return assets, total, nil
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

func (s *TeamService) teamMemberUserIDs(userID uint, teamID uint) ([]uint, []models.TeamMember, error) {
	if err := s.requireTeamManager(userID, teamID); err != nil {
		return nil, nil, err
	}

	var members []models.TeamMember
	if err := s.db.Preload("User").Where("team_id = ?", teamID).
		Order("CASE role WHEN 'owner' THEN 1 WHEN 'admin' THEN 2 WHEN 'member' THEN 3 ELSE 4 END, created_at ASC").
		Find(&members).Error; err != nil {
		return nil, nil, err
	}
	ids := make([]uint, 0, len(members))
	for _, member := range members {
		ids = append(ids, member.UserID)
	}
	return ids, members, nil
}

func (s *TeamService) countGenerationCalls(userIDs []uint, since time.Time) (int64, error) {
	var imageCount int64
	if err := s.db.Model(&models.ImageGeneration{}).Where("user_id IN ? AND created_at >= ?", userIDs, since).Count(&imageCount).Error; err != nil {
		return 0, err
	}
	var videoCount int64
	if err := s.db.Model(&models.VideoGeneration{}).Where("user_id IN ? AND created_at >= ?", userIDs, since).Count(&videoCount).Error; err != nil {
		return 0, err
	}
	return imageCount + videoCount, nil
}

func (s *TeamService) sumTransactionTokens(userIDs []uint, since time.Time) (int64, error) {
	var total int64
	err := s.db.Model(&models.CreditTransaction{}).
		Where("user_id IN ? AND created_at >= ?", userIDs, since).
		Select("COALESCE(SUM(COALESCE(total_tokens, 0)), 0)").
		Scan(&total).Error
	return total, err
}

func (s *TeamService) sumConsumedCredits(userIDs []uint, since time.Time) (int64, error) {
	var total int64
	err := s.db.Model(&models.CreditTransaction{}).
		Where("user_id IN ? AND created_at >= ?", userIDs, since).
		Select("COALESCE(SUM(CASE WHEN amount < 0 THEN -amount ELSE 0 END), 0)").
		Scan(&total).Error
	return total, err
}

func (s *TeamService) memberModelUsage(userID uint, since time.Time) ([]TeamModelUsage, error) {
	type row struct {
		ServiceType string
		Model       string
		Calls       int64
		Tokens      int64
		Credits     int64
	}

	var rows []row
	err := s.db.Model(&models.CreditTransaction{}).
		Where("user_id = ? AND created_at >= ?", userID, since).
		Where("(service_type IS NOT NULL OR model IS NOT NULL)").
		Select(`
			COALESCE(service_type, 'unknown') AS service_type,
			COALESCE(NULLIF(model, ''), 'unknown') AS model,
			COUNT(DISTINCT COALESCE(reference_id, CAST(id AS CHAR))) AS calls,
			COALESCE(SUM(COALESCE(total_tokens, 0)), 0) AS tokens,
			COALESCE(SUM(CASE WHEN amount < 0 THEN -amount ELSE 0 END), 0) AS credits
		`).
		Group("COALESCE(service_type, 'unknown'), COALESCE(NULLIF(model, ''), 'unknown')").
		Order("tokens DESC, credits DESC, calls DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]TeamModelUsage, 0, len(rows))
	for _, item := range rows {
		result = append(result, TeamModelUsage{
			ServiceType:          item.ServiceType,
			Model:                item.Model,
			Calls:                item.Calls,
			Tokens:               item.Tokens,
			Credits:              item.Credits,
			TokenPricePerMillion: s.tokenPriceForModel(item.ServiceType, item.Model),
		})
	}
	return result, nil
}

func (s *TeamService) tokenPriceForModel(serviceType string, modelName string) float64 {
	serviceType = strings.TrimSpace(serviceType)
	modelName = strings.TrimSpace(modelName)
	if serviceType == "" || modelName == "" {
		return 0
	}

	var configs []models.AIServiceConfig
	if err := s.db.Where("user_id = ? AND service_type = ? AND is_active = ?", 0, serviceType, true).
		Order("priority DESC, created_at DESC").
		Find(&configs).Error; err != nil {
		return 0
	}

	normalizedTarget := strings.ToLower(modelName)
	for _, cfg := range configs {
		for _, model := range cfg.Model {
			if strings.EqualFold(strings.TrimSpace(model), modelName) {
				return cfg.TokenPricePerMillion
			}
		}
	}
	for _, cfg := range configs {
		for _, model := range cfg.Model {
			normalizedModel := strings.ToLower(strings.TrimSpace(model))
			if normalizedModel != "" && strings.Contains(normalizedTarget, normalizedModel) {
				return cfg.TokenPricePerMillion
			}
		}
	}
	return 0
}

func (s *TeamService) latestModelActivity(userID uint) (string, *time.Time, error) {
	var latestImage models.ImageGeneration
	imageErr := s.db.Where("user_id = ?", userID).Order("created_at DESC").First(&latestImage).Error
	if imageErr != nil && !errors.Is(imageErr, gorm.ErrRecordNotFound) {
		return "", nil, imageErr
	}

	var latestVideo models.VideoGeneration
	videoErr := s.db.Where("user_id = ?", userID).Order("created_at DESC").First(&latestVideo).Error
	if videoErr != nil && !errors.Is(videoErr, gorm.ErrRecordNotFound) {
		return "", nil, videoErr
	}

	if imageErr == nil && (videoErr != nil || latestImage.CreatedAt.After(latestVideo.CreatedAt)) {
		createdAt := latestImage.CreatedAt
		return latestImage.Model, &createdAt, nil
	}
	if videoErr == nil {
		createdAt := latestVideo.CreatedAt
		return latestVideo.Model, &createdAt, nil
	}
	return "", nil, nil
}

type usageAggregate struct {
	Tokens  int
	Credits int
}

func (s *TeamService) usageByBillingRefs(refIDs []string) (map[string]usageAggregate, error) {
	result := make(map[string]usageAggregate)
	if len(refIDs) == 0 {
		return result, nil
	}

	var txns []models.CreditTransaction
	if err := s.db.Where("reference_id IN ?", uniqueStrings(refIDs)).Find(&txns).Error; err != nil {
		return nil, err
	}
	for _, txn := range txns {
		ref := derefString(txn.ReferenceID)
		if ref == "" {
			continue
		}
		usage := result[ref]
		usage.Tokens += derefInt(txn.TotalTokens)
		usage.Credits += consumedAmount(txn.Amount)
		result[ref] = usage
	}
	return result, nil
}

func dayAndMonthStart() (time.Time, time.Time) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return todayStart, monthStart
}

func memberUserMap(members []models.TeamMember) map[uint]*models.User {
	result := make(map[uint]*models.User, len(members))
	for i := range members {
		if members[i].User != nil {
			result[members[i].UserID] = members[i].User
		}
	}
	return result
}

func memberUserIDByMembershipID(members []models.TeamMember, memberID uint) (uint, bool) {
	for _, member := range members {
		if member.ID == memberID {
			return member.UserID, true
		}
	}
	return 0, false
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func derefInt(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func consumedAmount(amount int) int {
	if amount < 0 {
		return -amount
	}
	return 0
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
