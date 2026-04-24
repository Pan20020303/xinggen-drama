package services

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	models "github.com/drama-generator/backend/domain/models"
	"github.com/drama-generator/backend/infrastructure/external/ffmpeg"
	"github.com/drama-generator/backend/pkg/logger"
	"gorm.io/gorm"
)

type AssetService struct {
	db          *gorm.DB
	log         *logger.Logger
	ffmpeg      *ffmpeg.FFmpeg
	teamService *TeamService
}

func NewAssetService(db *gorm.DB, log *logger.Logger, teamService *TeamService) *AssetService {
	return &AssetService{
		db:          db,
		log:         log,
		ffmpeg:      ffmpeg.NewFFmpeg(log),
		teamService: teamService,
	}
}

type CreateAssetRequest struct {
	DramaID      *string          `json:"drama_id"`
	TeamID       *uint            `json:"team_id"`
	Name         string           `json:"name" binding:"required"`
	Description  *string          `json:"description"`
	Type         models.AssetType `json:"type" binding:"required"`
	Category     *string          `json:"category"`
	URL          string           `json:"url" binding:"required"`
	ThumbnailURL *string          `json:"thumbnail_url"`
	LocalPath    *string          `json:"local_path"`
	FileSize     *int64           `json:"file_size"`
	MimeType     *string          `json:"mime_type"`
	Width        *int             `json:"width"`
	Height       *int             `json:"height"`
	Duration     *int             `json:"duration"`
	Format       *string          `json:"format"`
	ImageGenID   *uint            `json:"image_gen_id"`
	VideoGenID   *uint            `json:"video_gen_id"`
	TagIDs       []uint           `json:"tag_ids"`
}

type UpdateAssetRequest struct {
	Name         *string `json:"name"`
	Description  *string `json:"description"`
	Category     *string `json:"category"`
	ThumbnailURL *string `json:"thumbnail_url"`
	TagIDs       []uint  `json:"tag_ids"`
	IsFavorite   *bool   `json:"is_favorite"`
}

type ListAssetsRequest struct {
	DramaID      *string           `json:"drama_id"`
	TeamID       *uint             `json:"team_id"`
	EpisodeID    *uint             `json:"episode_id"`
	StoryboardID *uint             `json:"storyboard_id"`
	Type         *models.AssetType `json:"type"`
	Category     string            `json:"category"`
	TagIDs       []uint            `json:"tag_ids"`
	IsFavorite   *bool             `json:"is_favorite"`
	Search       string            `json:"search"`
	Page         int               `json:"page"`
	PageSize     int               `json:"page_size"`
}

func (s *AssetService) CreateAsset(userID uint, req *CreateAssetRequest) (*models.Asset, error) {
	if req.TeamID != nil {
		if s.teamService == nil {
			return nil, fmt.Errorf("team service is unavailable")
		}
		if err := s.teamService.CanUseTeamAssets(userID, *req.TeamID, true); err != nil {
			return nil, err
		}
	}

	var dramaID *uint
	if req.DramaID != nil && *req.DramaID != "" {
		id, err := strconv.ParseUint(*req.DramaID, 10, 32)
		if err == nil {
			uid := uint(id)
			dramaID = &uid
		}
	}

	if dramaID != nil {
		var drama models.Drama
		if err := s.db.Where("id = ?", *dramaID).First(&drama).Error; err != nil {
			return nil, fmt.Errorf("drama not found")
		}
	}

	asset := &models.Asset{
		UserID:       userID,
		TeamID:       req.TeamID,
		DramaID:      dramaID,
		Name:         req.Name,
		Description:  req.Description,
		Type:         req.Type,
		Category:     req.Category,
		URL:          req.URL,
		ThumbnailURL: req.ThumbnailURL,
		LocalPath:    req.LocalPath,
		FileSize:     req.FileSize,
		MimeType:     req.MimeType,
		Width:        req.Width,
		Height:       req.Height,
		Duration:     req.Duration,
		Format:       req.Format,
		ImageGenID:   req.ImageGenID,
		VideoGenID:   req.VideoGenID,
	}

	if err := s.db.Create(asset).Error; err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	return asset, nil
}

func (s *AssetService) UpdateAsset(userID uint, assetID uint, req *UpdateAssetRequest) (*models.Asset, error) {
	var asset models.Asset
	if err := s.db.Where("id = ?", assetID).First(&asset).Error; err != nil {
		return nil, fmt.Errorf("asset not found")
	}
	if err := s.ensureAssetWriteAccess(userID, &asset); err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})
	if req.Name != nil {
		updates["name"] = *req.Name
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Category != nil {
		updates["category"] = *req.Category
	}
	if req.ThumbnailURL != nil {
		updates["thumbnail_url"] = *req.ThumbnailURL
	}
	if req.IsFavorite != nil {
		updates["is_favorite"] = *req.IsFavorite
	}

	if len(updates) > 0 {
		if err := s.db.Model(&asset).Updates(updates).Error; err != nil {
			return nil, fmt.Errorf("failed to update asset: %w", err)
		}
	}

	if err := s.db.First(&asset, assetID).Error; err != nil {
		return nil, err
	}

	return &asset, nil
}

func (s *AssetService) GetAsset(userID uint, assetID uint) (*models.Asset, error) {
	var asset models.Asset
	if err := s.db.Where("id = ?", assetID).First(&asset).Error; err != nil {
		return nil, err
	}
	if err := s.ensureAssetReadAccess(userID, &asset); err != nil {
		return nil, err
	}

	s.db.Model(&asset).UpdateColumn("view_count", gorm.Expr("view_count + ?", 1))

	return &asset, nil
}

func (s *AssetService) ListAssets(userID uint, req *ListAssetsRequest) ([]models.Asset, int64, error) {
	query := s.db.Model(&models.Asset{})
	if req.TeamID != nil {
		if s.teamService == nil {
			return nil, 0, fmt.Errorf("team service is unavailable")
		}
		if err := s.teamService.CanUseTeamAssets(userID, *req.TeamID, false); err != nil {
			return nil, 0, err
		}
		query = query.Where("team_id = ?", *req.TeamID)
	} else {
		query = query.Where("user_id = ? AND team_id IS NULL", userID)
	}

	if req.DramaID != nil {
		var dramaID uint64
		dramaID, _ = strconv.ParseUint(*req.DramaID, 10, 32)
		query = query.Where("drama_id = ?", uint(dramaID))
	}

	if req.EpisodeID != nil {
		query = query.Where("episode_id = ?", *req.EpisodeID)
	}

	if req.StoryboardID != nil {
		query = query.Where("storyboard_id = ?", *req.StoryboardID)
	}

	if req.Type != nil {
		query = query.Where("type = ?", *req.Type)
	}

	if req.Category != "" {
		query = query.Where("category = ?", req.Category)
	}

	if req.IsFavorite != nil {
		query = query.Where("is_favorite = ?", *req.IsFavorite)
	}

	if req.Search != "" {
		searchTerm := "%" + strings.ToLower(req.Search) + "%"
		query = query.Where("LOWER(name) LIKE ? OR LOWER(description) LIKE ?", searchTerm, searchTerm)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var assets []models.Asset
	offset := (req.Page - 1) * req.PageSize
	if err := query.Order("created_at DESC").
		Offset(offset).Limit(req.PageSize).Find(&assets).Error; err != nil {
		return nil, 0, err
	}

	return assets, total, nil
}

func (s *AssetService) DeleteAsset(userID uint, assetID uint) error {
	var asset models.Asset
	if err := s.db.Where("id = ?", assetID).First(&asset).Error; err != nil {
		return fmt.Errorf("asset not found")
	}
	if err := s.ensureAssetWriteAccess(userID, &asset); err != nil {
		return err
	}
	return s.db.Delete(&asset).Error
}

func (s *AssetService) ImportFromImageGen(userID uint, imageGenID uint) (*models.Asset, error) {
	var existing models.Asset
	if err := s.db.Where("user_id = ? AND image_gen_id = ?", userID, imageGenID).First(&existing).Error; err == nil {
		return &existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to query existing asset: %w", err)
	}

	var imageGen models.ImageGeneration
	if err := s.db.Where("id = ? AND user_id = ?", imageGenID, userID).First(&imageGen).Error; err != nil {
		return nil, fmt.Errorf("image generation not found")
	}

	if imageGen.Status != models.ImageStatusCompleted || imageGen.ImageURL == nil {
		return nil, fmt.Errorf("image is not ready")
	}

	category := "图片素材"
	var dramaID *uint
	if imageGen.DramaID != nil && *imageGen.DramaID != 0 {
		dramaID = imageGen.DramaID
	}
	asset := &models.Asset{
		UserID:     userID,
		Name:       fmt.Sprintf("Image_%d", imageGen.ID),
		Type:       models.AssetTypeImage,
		URL:        *imageGen.ImageURL,
		DramaID:    dramaID,
		Category:   &category,
		ImageGenID: &imageGenID,
		Width:      imageGen.Width,
		Height:     imageGen.Height,
	}

	if err := s.db.Create(asset).Error; err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	return asset, nil
}

func (s *AssetService) ImportFromVideoGen(userID uint, videoGenID uint) (*models.Asset, error) {
	var existing models.Asset
	if err := s.db.Where("user_id = ? AND video_gen_id = ?", userID, videoGenID).First(&existing).Error; err == nil {
		return &existing, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("failed to query existing asset: %w", err)
	}

	var videoGen models.VideoGeneration
	if err := s.db.Preload("Storyboard.Episode").Where("id = ? AND user_id = ?", videoGenID, userID).First(&videoGen).Error; err != nil {
		return nil, fmt.Errorf("video generation not found")
	}

	if videoGen.Status != models.VideoStatusCompleted || videoGen.VideoURL == nil {
		return nil, fmt.Errorf("video is not ready")
	}

	var dramaID *uint
	if videoGen.DramaID != nil && *videoGen.DramaID > 0 {
		dramaID = videoGen.DramaID
	}
	category := "视频素材"

	var episodeID *uint
	var storyboardNum *int
	if videoGen.Storyboard != nil {
		episodeID = &videoGen.Storyboard.Episode.ID
		storyboardNum = &videoGen.Storyboard.StoryboardNumber
	}

	asset := &models.Asset{
		UserID:        userID,
		Name:          fmt.Sprintf("Video_%d", videoGen.ID),
		Type:          models.AssetTypeVideo,
		URL:           *videoGen.VideoURL,
		LocalPath:     videoGen.LocalPath, // 同步 local_path 到 assets 表
		DramaID:       dramaID,
		EpisodeID:     episodeID,
		StoryboardID:  videoGen.StoryboardID,
		StoryboardNum: storyboardNum,
		VideoGenID:    &videoGenID,
		Category:      &category,
		Duration:      videoGen.Duration,
		Width:         videoGen.Width,
		Height:        videoGen.Height,
	}

	if videoGen.FirstFrameURL != nil {
		asset.ThumbnailURL = videoGen.FirstFrameURL
	}

	if err := s.db.Create(asset).Error; err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	return asset, nil
}

func (s *AssetService) ensureAssetReadAccess(userID uint, asset *models.Asset) error {
	if asset.TeamID != nil {
		if s.teamService == nil {
			return fmt.Errorf("team service is unavailable")
		}
		return s.teamService.CanUseTeamAssets(userID, *asset.TeamID, false)
	}
	if asset.UserID != userID {
		return fmt.Errorf("asset not found")
	}
	return nil
}

func (s *AssetService) ensureAssetWriteAccess(userID uint, asset *models.Asset) error {
	if asset.TeamID != nil {
		if s.teamService == nil {
			return fmt.Errorf("team service is unavailable")
		}
		return s.teamService.CanUseTeamAssets(userID, *asset.TeamID, true)
	}
	if asset.UserID != userID {
		return fmt.Errorf("asset not found")
	}
	return nil
}
