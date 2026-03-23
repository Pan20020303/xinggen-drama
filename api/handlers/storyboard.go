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

type StoryboardHandler struct {
	storyboardService *services.StoryboardService
	taskService       *services.TaskService
	log               *logger.Logger
}

func NewStoryboardHandler(storyboardService *services.StoryboardService, taskService *services.TaskService, log *logger.Logger) *StoryboardHandler {
	return &StoryboardHandler{
		storyboardService: storyboardService,
		taskService:       taskService,
		log:               log,
	}
}

// GenerateStoryboard 生成分镜头（异步）
func (h *StoryboardHandler) GenerateStoryboard(c *gin.Context) {
	userID, err := tenant.GetUserID(c)
	if err != nil {
		response.Unauthorized(c, "用户未登录")
		return
	}

	episodeID := c.Param("episode_id")

	// 接收可选的 model 参数
	var req struct {
		Model string `json:"model"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		// 如果没有提供body或者解析失败，使用空字符串（使用默认模型）
		req.Model = ""
	}

	// 调用生成服务，该服务已经是异步的，会返回任务ID
	taskID, err := h.storyboardService.GenerateStoryboard(userID, episodeID, req.Model)
	if err != nil {
		if errors.Is(err, services.ErrInsufficientCredits) {
			response.Forbidden(c, "积分不足")
			return
		}
		h.log.Errorw("Failed to generate storyboard", "error", err, "episode_id", episodeID)
		response.InternalError(c, err.Error())
		return
	}

	// 立即返回任务ID
	response.Success(c, gin.H{
		"task_id": taskID,
		"status":  "pending",
		"message": "分镜头生成任务已创建，正在后台处理...",
	})
}

// UpdateStoryboard 更新分镜
func (h *StoryboardHandler) UpdateStoryboard(c *gin.Context) {
	storyboardID := c.Param("id")

	var req map[string]interface{}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request body")
		return
	}

	err := h.storyboardService.UpdateStoryboard(storyboardID, req)
	if err != nil {
		h.log.Errorw("Failed to update storyboard", "error", err)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "Storyboard updated successfully"})
}

// OptimizeVideoPrompt 使用大语言模型优化视频提示词
func (h *StoryboardHandler) OptimizeVideoPrompt(c *gin.Context) {
	userID, err := tenant.GetUserID(c)
	if err != nil {
		response.Unauthorized(c, "用户未登录")
		return
	}

	storyboardID := c.Param("id")

	var req struct {
		Prompt string `json:"prompt"`
		Model  string `json:"model"`
	}
	_ = c.ShouldBindJSON(&req)

	optimized, err := h.storyboardService.OptimizeVideoPrompt(userID, storyboardID, req.Prompt, req.Model)
	if err != nil {
		if errors.Is(err, services.ErrInsufficientCredits) {
			response.Forbidden(c, "积分不足")
			return
		}
		if err.Error() == "storyboard not found" {
			response.NotFound(c, "镜头不存在")
			return
		}
		h.log.Errorw("Failed to optimize video prompt", "error", err, "storyboard_id", storyboardID)
		response.InternalError(c, "优化提示词失败")
		return
	}

	response.Success(c, gin.H{
		"prompt": optimized,
	})
}

func (h *StoryboardHandler) OptimizeVideoPromptText(c *gin.Context) {
	userID, err := tenant.GetUserID(c)
	if err != nil {
		response.Unauthorized(c, "用户未登录")
		return
	}

	var req struct {
		Prompt string `json:"prompt" binding:"required"`
		Model  string `json:"model"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	optimized, err := h.storyboardService.OptimizeFreeformVideoPrompt(userID, req.Prompt, req.Model)
	if err != nil {
		if errors.Is(err, services.ErrInsufficientCredits) {
			response.Forbidden(c, "积分不足")
			return
		}
		if err.Error() == "empty prompt" {
			response.BadRequest(c, "提示词为空，无法优化")
			return
		}
		h.log.Errorw("Failed to optimize freeform video prompt", "error", err, "user_id", userID)
		response.InternalError(c, "优化提示词失败")
		return
	}

	response.Success(c, gin.H{
		"prompt": optimized,
	})
}

// CreateStoryboard 创建分镜
func (h *StoryboardHandler) CreateStoryboard(c *gin.Context) {
	var req services.CreateStoryboardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	sb, err := h.storyboardService.CreateStoryboard(&req)
	if err != nil {
		h.log.Errorw("Failed to create storyboard", "error", err)
		response.InternalError(c, err.Error())
		return
	}

	response.Created(c, sb)
}

// DeleteStoryboard 删除分镜
func (h *StoryboardHandler) DeleteStoryboard(c *gin.Context) {
	storyboardIDStr := c.Param("id")
	storyboardID, err := strconv.ParseUint(storyboardIDStr, 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid ID")
		return
	}

	if err := h.storyboardService.DeleteStoryboard(uint(storyboardID)); err != nil {
		h.log.Errorw("Failed to delete storyboard", "error", err)
		response.InternalError(c, err.Error())
		return
	}

	response.Success(c, nil)
}
