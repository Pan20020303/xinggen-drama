package handlers

import (
	"errors"
	"strconv"

	"github.com/drama-generator/backend/application/services"
	"github.com/drama-generator/backend/pkg/logger"
	"github.com/drama-generator/backend/pkg/response"
	"github.com/drama-generator/backend/pkg/tenant"
	"github.com/gin-gonic/gin"
)

type TeamHandler struct {
	teamService *services.TeamService
	log         *logger.Logger
}

func NewTeamHandler(teamService *services.TeamService, log *logger.Logger) *TeamHandler {
	return &TeamHandler{teamService: teamService, log: log}
}

func (h *TeamHandler) CreateTeam(c *gin.Context) {
	userID, err := tenant.GetUserID(c)
	if err != nil {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req services.CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	team, err := h.teamService.CreateTeam(userID, &req)
	if err != nil {
		h.log.Errorw("create team failed", "error", err, "user_id", userID)
		response.InternalError(c, "创建团队失败")
		return
	}

	response.Created(c, team)
}

func (h *TeamHandler) ListTeams(c *gin.Context) {
	userID, err := tenant.GetUserID(c)
	if err != nil {
		response.Unauthorized(c, "用户未登录")
		return
	}

	teams, err := h.teamService.ListTeams(userID)
	if err != nil {
		h.log.Errorw("list teams failed", "error", err, "user_id", userID)
		response.InternalError(c, "获取团队列表失败")
		return
	}

	response.Success(c, teams)
}

func (h *TeamHandler) GetTeam(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}

	team, err := h.teamService.GetTeam(userID, teamID)
	if err != nil {
		h.handleTeamError(c, err, "获取团队失败")
		return
	}

	response.Success(c, team)
}

func (h *TeamHandler) ListMembers(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}

	members, err := h.teamService.ListMembers(userID, teamID)
	if err != nil {
		h.handleTeamError(c, err, "获取成员列表失败")
		return
	}

	response.Success(c, members)
}

func (h *TeamHandler) CreateInvite(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}

	var req services.CreateTeamInviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	invite, err := h.teamService.CreateInvite(userID, teamID, &req)
	if err != nil {
		h.handleTeamError(c, err, "创建邀请失败")
		return
	}

	response.Created(c, invite)
}

func (h *TeamHandler) JoinByInvite(c *gin.Context) {
	userID, err := tenant.GetUserID(c)
	if err != nil {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req services.JoinTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	member, err := h.teamService.JoinByInvite(userID, req.Code)
	if err != nil {
		h.handleTeamError(c, err, "加入团队失败")
		return
	}

	response.Success(c, member)
}

func (h *TeamHandler) UpdateMemberRole(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}
	memberID, ok := parseUintParam(c, "member_id")
	if !ok {
		response.BadRequest(c, "无效的成员 ID")
		return
	}

	var req services.UpdateTeamMemberRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	member, err := h.teamService.UpdateMemberRole(userID, teamID, memberID, req.Role)
	if err != nil {
		h.handleTeamError(c, err, "修改成员角色失败")
		return
	}

	response.Success(c, member)
}

func (h *TeamHandler) UpdateMemberDisplayName(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}
	memberID, ok := parseUintParam(c, "member_id")
	if !ok {
		response.BadRequest(c, "invalid member id")
		return
	}

	var req services.UpdateTeamMemberDisplayNameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	member, err := h.teamService.UpdateMemberDisplayName(userID, teamID, memberID, req.DisplayName)
	if err != nil {
		h.handleTeamError(c, err, "更新成员名称失败")
		return
	}

	response.Success(c, member)
}

func (h *TeamHandler) RemoveMember(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}
	memberID, ok := parseUintParam(c, "member_id")
	if !ok {
		response.BadRequest(c, "无效的成员 ID")
		return
	}

	if err := h.teamService.RemoveMember(userID, teamID, memberID); err != nil {
		h.handleTeamError(c, err, "移除成员失败")
		return
	}

	response.Success(c, gin.H{"deleted": true})
}

func (h *TeamHandler) GetAnalyticsSummary(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}

	summary, err := h.teamService.GetAnalyticsSummary(userID, teamID)
	if err != nil {
		h.handleTeamError(c, err, "获取团队用量概览失败")
		return
	}
	response.Success(c, summary)
}

func (h *TeamHandler) GetMemberAnalytics(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}

	items, err := h.teamService.ListMemberAnalytics(userID, teamID)
	if err != nil {
		h.handleTeamError(c, err, "获取成员用量失败")
		return
	}
	response.Success(c, items)
}

func (h *TeamHandler) ListUsageLogs(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	filters := services.TeamUsageLogFilters{
		ServiceType: c.Query("service_type"),
		Page:        page,
		PageSize:    pageSize,
	}
	if value := c.Query("member_id"); value != "" {
		id, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			response.BadRequest(c, "无效的成员ID")
			return
		}
		memberID := uint(id)
		filters.MemberID = &memberID
	}

	items, total, err := h.teamService.ListUsageLogs(userID, teamID, filters)
	if err != nil {
		h.handleTeamError(c, err, "获取调用记录失败")
		return
	}
	response.SuccessWithPagination(c, items, total, page, pageSize)
}

func (h *TeamHandler) ListMemberAssets(c *gin.Context) {
	userID, teamID, ok := h.getUserAndTeamID(c)
	if !ok {
		return
	}
	memberID, ok := parseUintParam(c, "member_id")
	if !ok {
		response.BadRequest(c, "无效的成员ID")
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "40"))

	items, total, err := h.teamService.ListMemberAssets(userID, teamID, memberID, c.Query("type"), page, pageSize)
	if err != nil {
		h.handleTeamError(c, err, "获取成员素材失败")
		return
	}
	response.SuccessWithPagination(c, items, total, page, pageSize)
}

func (h *TeamHandler) getUserAndTeamID(c *gin.Context) (uint, uint, bool) {
	userID, err := tenant.GetUserID(c)
	if err != nil {
		response.Unauthorized(c, "用户未登录")
		return 0, 0, false
	}

	teamID, ok := parseUintParam(c, "id")
	if !ok {
		response.BadRequest(c, "无效的团队 ID")
		return 0, 0, false
	}

	return userID, teamID, true
}

func (h *TeamHandler) handleTeamError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, services.ErrTeamForbidden):
		response.Forbidden(c, "没有团队权限")
	case errors.Is(err, services.ErrTeamNotFound):
		response.NotFound(c, "团队或成员不存在")
	case errors.Is(err, services.ErrTeamInviteInvalid):
		response.BadRequest(c, "邀请链接无效或已过期")
	case errors.Is(err, services.ErrTeamRoleInvalid):
		response.BadRequest(c, "无效的团队角色")
	case errors.Is(err, services.ErrTeamNameInvalid):
		response.BadRequest(c, "成员名称最多 40 个字符")
	default:
		h.log.Errorw("team operation failed", "error", err)
		response.InternalError(c, fallback)
	}
}

func parseUintParam(c *gin.Context, name string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 32)
	if err != nil {
		return 0, false
	}
	return uint(id), true
}
