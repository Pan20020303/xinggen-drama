package services

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	models "github.com/drama-generator/backend/domain/models"
	"github.com/drama-generator/backend/infrastructure/external/ffmpeg"
	"github.com/drama-generator/backend/infrastructure/storage"
	"github.com/drama-generator/backend/pkg/config"
	"github.com/drama-generator/backend/pkg/logger"
	"github.com/drama-generator/backend/pkg/usage"
	"github.com/drama-generator/backend/pkg/utils"
	"github.com/drama-generator/backend/pkg/video"
	"gorm.io/gorm"
)

type VideoGenerationService struct {
	db              *gorm.DB
	transferService *ResourceTransferService
	log             *logger.Logger
	localStorage    *storage.LocalStorage
	aiService       *AIService
	billingService  *BillingService
	ffmpeg          *ffmpeg.FFmpeg
	promptI18n      *PromptI18n
	runner          *TaskRunner
	dispatcher      JobDispatcher
}

const (
	videoPollMaxAttempts               = 300
	videoPollInterval                  = 10 * time.Second
	maxVideoReferenceImageDataURIBytes = 1200 * 1024
)

func isVideoReferenceURL(url string) bool {
	normalized := strings.ToLower(strings.TrimSpace(url))
	return strings.HasPrefix(normalized, "data:video/") ||
		strings.HasPrefix(normalized, "file://") ||
		strings.Contains(normalized, ".mp4") ||
		strings.Contains(normalized, ".mov") ||
		strings.Contains(normalized, ".webm") ||
		strings.Contains(normalized, ".mkv") ||
		strings.Contains(normalized, ".avi")
}

func isAudioReferenceURL(url string) bool {
	normalized := strings.ToLower(strings.TrimSpace(url))
	return strings.HasPrefix(normalized, "data:audio/") ||
		strings.Contains(normalized, ".mp3") ||
		strings.Contains(normalized, ".wav") ||
		strings.Contains(normalized, ".m4a") ||
		strings.Contains(normalized, ".aac") ||
		strings.Contains(normalized, ".ogg") ||
		strings.Contains(normalized, ".oga") ||
		strings.Contains(normalized, ".flac") ||
		strings.Contains(normalized, ".amr")
}

func NewVideoGenerationService(db *gorm.DB, cfg *config.Config, transferService *ResourceTransferService, localStorage *storage.LocalStorage, aiService *AIService, dispatcher JobDispatcher, log *logger.Logger, promptI18n *PromptI18n) *VideoGenerationService {
	service := &VideoGenerationService{
		db:              db,
		localStorage:    localStorage,
		transferService: transferService,
		aiService:       aiService,
		billingService:  NewBillingService(db, cfg, log),
		log:             log,
		ffmpeg:          ffmpeg.NewFFmpeg(log),
		promptI18n:      promptI18n,
		runner:          NewTaskRunner(log, 6),
		dispatcher:      dispatcher,
	}

	service.runner.Submit("video.recover_pending_tasks", func() {
		service.RecoverPendingTasks()
	})

	return service
}

func parseOptionalVideoDramaID(dramaID string) (*uint, error) {
	if strings.TrimSpace(dramaID) == "" {
		return nil, nil
	}

	parsed64, err := strconv.ParseUint(strings.TrimSpace(dramaID), 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid drama_id: %w", err)
	}

	parsed := uint(parsed64)
	return &parsed, nil
}

type GenerateVideoRequest struct {
	StoryboardID *uint  `json:"storyboard_id"`
	DramaID      string `json:"drama_id"`
	ImageGenID   *uint  `json:"image_gen_id"`

	// 鍙傝€冨浘妯″紡锛歴ingle, first_last, multiple, none
	ReferenceMode string `json:"reference_mode"`

	// 鍗曞浘妯″紡
	ImageURL       string  `json:"image_url"`
	ImageLocalPath *string `json:"image_local_path"` // 鍗曞浘妯″紡鐨勬湰鍦拌矾寰?
	// First and last frame mode.
	FirstFrameURL       *string `json:"first_frame_url"`
	FirstFrameLocalPath *string `json:"first_frame_local_path"` // 棣栧抚鏈湴璺緞
	LastFrameURL        *string `json:"last_frame_url"`
	LastFrameLocalPath  *string `json:"last_frame_local_path"` // 灏惧抚鏈湴璺緞

	// 澶氬浘妯″紡
	ReferenceImageURLs []string `json:"reference_image_urls"`
	ReferenceVideoURLs []string `json:"reference_video_urls"`
	ReferenceVoiceURLs []string `json:"reference_voice_urls"`
	ReferenceMap       any      `json:"reference_map"`

	Prompt        string  `json:"prompt" binding:"required,min=5,max=5000"`
	Provider      string  `json:"provider"`
	Model         string  `json:"model"`
	Duration      *int    `json:"duration"`
	FPS           *int    `json:"fps"`
	Resolution    *string `json:"resolution"`
	AspectRatio   *string `json:"aspect_ratio"`
	Style         *string `json:"style"`
	MotionLevel   *int    `json:"motion_level"`
	CameraMotion  *string `json:"camera_motion"`
	Seed          *int64  `json:"seed"`
	GenerateAudio *bool   `json:"generate_audio"`
	Watermark     *bool   `json:"watermark"`
}

func (s *VideoGenerationService) GenerateVideo(userID uint, request *GenerateVideoRequest) (*models.VideoGeneration, error) {
	if request.StoryboardID != nil {
		var storyboard models.Storyboard
		if err := s.db.Preload("Episode").Where("id = ? AND user_id = ?", *request.StoryboardID, userID).First(&storyboard).Error; err != nil {
			return nil, fmt.Errorf("storyboard not found")
		}
		if fmt.Sprintf("%d", storyboard.Episode.DramaID) != request.DramaID {
			return nil, fmt.Errorf("storyboard does not belong to drama")
		}
	}

	if request.ImageGenID != nil {
		var imageGen models.ImageGeneration
		if err := s.db.Where("id = ? AND user_id = ?", *request.ImageGenID, userID).First(&imageGen).Error; err != nil {
			return nil, fmt.Errorf("image generation not found")
		}
	}

	dramaIDParsed, err := parseOptionalVideoDramaID(request.DramaID)
	if err != nil {
		return nil, err
	}

	provider := request.Provider
	if provider == "" {
		provider = "doubao"
	}

	cfg, actualModel, err := s.aiService.GetBillingConfig("video", request.Model, userID)
	if err != nil {
		return nil, err
	}
	billingDetail := "video_generation:toolbox"
	if request.DramaID != "" {
		billingDetail = "video_generation:" + request.DramaID
	}
	billingRefID, err := s.billingService.ReserveAI(userID, "video", actualModel, cfg.CreditCost, billingDetail)
	if err != nil {
		return nil, err
	}

	videoGen := &models.VideoGeneration{
		UserID:        userID,
		StoryboardID:  request.StoryboardID,
		DramaID:       dramaIDParsed,
		ImageGenID:    request.ImageGenID,
		Provider:      provider,
		Prompt:        request.Prompt,
		Model:         actualModel,
		Duration:      request.Duration,
		FPS:           request.FPS,
		Resolution:    request.Resolution,
		AspectRatio:   request.AspectRatio,
		Style:         request.Style,
		MotionLevel:   request.MotionLevel,
		CameraMotion:  request.CameraMotion,
		Seed:          request.Seed,
		GenerateAudio: request.GenerateAudio,
		Watermark:     request.Watermark,
		Status:        models.VideoStatusPending,
	}
	if billingRefID != "" {
		videoGen.BillingRefID = &billingRefID
	}

	// Apply the requested reference mode if the caller specified one.
	if request.ReferenceMode != "" {
		videoGen.ReferenceMode = &request.ReferenceMode
	}
	if request.ReferenceMap != nil {
		if referenceMapJSON, err := json.Marshal(request.ReferenceMap); err == nil {
			referenceMapStr := string(referenceMapJSON)
			videoGen.ReferenceMap = &referenceMapStr
		}
	}
	buildStoredReferenceURLs := func() []string {
		referenceURLs := append([]string{}, request.ReferenceImageURLs...)
		referenceURLs = append(referenceURLs, request.ReferenceVideoURLs...)
		referenceURLs = append(referenceURLs, request.ReferenceVoiceURLs...)
		return referenceURLs
	}

	switch request.ReferenceMode {
	case "single":
		// 鍗曞浘妯″紡 - 浼樺厛浣跨敤 local_path
		if request.ImageLocalPath != nil && *request.ImageLocalPath != "" {
			videoGen.ImageURL = request.ImageLocalPath
		} else if request.ImageURL != "" {
			videoGen.ImageURL = &request.ImageURL
		}
	case "first_last":
		// 棣栧熬甯фā寮?- 浼樺厛浣跨敤 local_path
		if request.FirstFrameLocalPath != nil && *request.FirstFrameLocalPath != "" {
			videoGen.FirstFrameURL = request.FirstFrameLocalPath
		} else if request.FirstFrameURL != nil {
			videoGen.FirstFrameURL = request.FirstFrameURL
		}
		if request.LastFrameLocalPath != nil && *request.LastFrameLocalPath != "" {
			videoGen.LastFrameURL = request.LastFrameLocalPath
		} else if request.LastFrameURL != nil {
			videoGen.LastFrameURL = request.LastFrameURL
		}
	case "multiple":
		// 澶氬浘妯″紡
		referenceURLs := buildStoredReferenceURLs()
		if len(referenceURLs) > 0 {
			referenceImagesJSON, err := json.Marshal(referenceURLs)
			if err == nil {
				referenceImagesStr := string(referenceImagesJSON)
				videoGen.ReferenceImageURLs = &referenceImagesStr
			}
		}
	case "none":
		// 鏃犲弬鑰冨浘锛岀函鏂囨湰鐢熸垚
	default:
		// Backward compatibility: infer the reference mode from legacy fields.
		if request.ImageURL != "" {
			videoGen.ImageURL = &request.ImageURL
			mode := "single"
			videoGen.ReferenceMode = &mode
		} else if request.FirstFrameURL != nil || request.LastFrameURL != nil {
			videoGen.FirstFrameURL = request.FirstFrameURL
			videoGen.LastFrameURL = request.LastFrameURL
			mode := "first_last"
			videoGen.ReferenceMode = &mode
		} else if len(request.ReferenceImageURLs) > 0 || len(request.ReferenceVideoURLs) > 0 || len(request.ReferenceVoiceURLs) > 0 {
			referenceImagesJSON, err := json.Marshal(buildStoredReferenceURLs())
			if err == nil {
				referenceImagesStr := string(referenceImagesJSON)
				videoGen.ReferenceImageURLs = &referenceImagesStr
				mode := "multiple"
				videoGen.ReferenceMode = &mode
			}
		}
	}

	if err := s.db.Create(videoGen).Error; err != nil {
		if billingRefID != "" {
			_ = s.billingService.RefundAI(billingRefID)
		}
		return nil, fmt.Errorf("failed to create record: %w", err)
	}

	// Start background goroutine to process video generation asynchronously
	// This allows the API to return immediately while video generation happens in background
	// CRITICAL: The goroutine will handle all video generation logic including API calls and polling
	if err := s.dispatchVideoGeneration(videoGen.ID); err != nil {
		s.log.Warnw("Failed to dispatch video generation through task bus, fallback to local runner", "error", err, "id", videoGen.ID)
		s.runner.Submit("video.process_generation", func() {
			s.ProcessVideoGeneration(videoGen.ID)
		})
	}

	return videoGen, nil
}

func (s *VideoGenerationService) dispatchVideoGeneration(videoGenID uint) error {
	if s.dispatcher == nil {
		return fmt.Errorf("task dispatcher not configured")
	}

	payload, err := json.Marshal(VideoGenerationJobPayload{VideoGenerationID: videoGenID})
	if err != nil {
		return fmt.Errorf("marshal video job payload: %w", err)
	}

	return s.dispatcher.Dispatch(AsyncJob{
		Type:    JobTypeVideoGeneration,
		Payload: payload,
	})
}

func (s *VideoGenerationService) dispatchVideoPollStatus(payload VideoPollStatusJobPayload, delay time.Duration) error {
	if s.dispatcher == nil {
		return fmt.Errorf("task dispatcher not configured")
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal video poll payload: %w", err)
	}

	return s.dispatcher.DispatchDelayed(AsyncJob{
		Type:    JobTypeVideoPollStatus,
		Payload: body,
	}, delay)
}

func (s *VideoGenerationService) ProcessVideoGeneration(videoGenID uint) {
	var videoGen models.VideoGeneration
	if err := s.db.First(&videoGen, videoGenID).Error; err != nil {
		s.log.Errorw("Failed to load video generation", "error", err, "id", videoGenID)
		return
	}

	// 鑾峰彇drama鐨剆tyle淇℃伅
	if videoGen.DramaID != nil {
		var drama models.Drama
		if err := s.db.First(&drama, *videoGen.DramaID).Error; err != nil {
			s.log.Warnw("Failed to load drama for style", "error", err, "drama_id", *videoGen.DramaID)
		}
	}

	s.db.Model(&videoGen).Update("status", models.VideoStatusProcessing)

	client, err := s.getVideoClient(videoGen.UserID, videoGen.Provider, videoGen.Model)
	if err != nil {
		s.log.Errorw("Failed to get video client", "error", err, "provider", videoGen.Provider, "model", videoGen.Model)
		s.updateVideoGenError(videoGenID, err.Error())
		return
	}

	s.log.Infow("Starting video generation", "id", videoGenID, "prompt", videoGen.Prompt, "provider", videoGen.Provider)

	var opts []video.VideoOption
	if videoGen.Model != "" {
		opts = append(opts, video.WithModel(videoGen.Model))
	}
	if videoGen.Duration != nil {
		opts = append(opts, video.WithDuration(*videoGen.Duration))
	}
	if videoGen.FPS != nil {
		opts = append(opts, video.WithFPS(*videoGen.FPS))
	}
	if videoGen.Resolution != nil {
		opts = append(opts, video.WithResolution(*videoGen.Resolution))
	}
	if videoGen.AspectRatio != nil {
		opts = append(opts, video.WithAspectRatio(*videoGen.AspectRatio))
	}
	if videoGen.Style != nil {
		opts = append(opts, video.WithStyle(*videoGen.Style))
	}
	if videoGen.MotionLevel != nil {
		opts = append(opts, video.WithMotionLevel(*videoGen.MotionLevel))
	}
	if videoGen.CameraMotion != nil {
		opts = append(opts, video.WithCameraMotion(*videoGen.CameraMotion))
	}
	if videoGen.Seed != nil {
		opts = append(opts, video.WithSeed(*videoGen.Seed))
	}
	if videoGen.GenerateAudio != nil {
		opts = append(opts, video.WithGenerateAudio(*videoGen.GenerateAudio))
	}
	if videoGen.Watermark != nil {
		opts = append(opts, video.WithWatermark(*videoGen.Watermark))
	}

	// 鏍规嵁鍙傝€冨浘妯″紡娣诲姞鐩稿簲鐨勯€夐」锛屽苟灏嗘湰鍦板浘鐗囪浆鎹负base64
	if videoGen.ReferenceMode != nil {
		switch *videoGen.ReferenceMode {
		case "first_last":
			// 棣栧熬甯фā寮?- 杞崲鏈湴鍥剧墖涓篵ase64
			if videoGen.FirstFrameURL != nil {
				firstFrameBase64, err := s.convertImageToBase64(*videoGen.FirstFrameURL)
				if err != nil {
					s.log.Warnw("Failed to convert first frame to base64, using original URL", "error", err)
					opts = append(opts, video.WithFirstFrame(*videoGen.FirstFrameURL))
				} else {
					opts = append(opts, video.WithFirstFrame(firstFrameBase64))
				}
			}
			if videoGen.LastFrameURL != nil {
				lastFrameBase64, err := s.convertImageToBase64(*videoGen.LastFrameURL)
				if err != nil {
					s.log.Warnw("Failed to convert last frame to base64, using original URL", "error", err)
					opts = append(opts, video.WithLastFrame(*videoGen.LastFrameURL))
				} else {
					opts = append(opts, video.WithLastFrame(lastFrameBase64))
				}
			}
		case "multiple":
			// 澶氬浘妯″紡 - 杞崲鏈湴鍥剧墖涓篵ase64
			if videoGen.ReferenceImageURLs != nil {
				var imageURLs []string
				if err := json.Unmarshal([]byte(*videoGen.ReferenceImageURLs), &imageURLs); err == nil {
					var base64Images []string
					var referenceVideos []string
					var referenceVoices []string
					for _, imgURL := range imageURLs {
						if isAudioReferenceURL(imgURL) {
							referenceVoices = append(referenceVoices, s.prepareVideoReferenceURL(imgURL))
							continue
						}
						if isVideoReferenceURL(imgURL) {
							referenceVideos = append(referenceVideos, s.prepareVideoReferenceURL(imgURL))
							continue
						}
						base64Img, err := s.convertImageToBase64(imgURL)
						if err != nil {
							s.log.Warnw("Failed to convert reference image to base64, using original URL", "error", err, "url", imgURL)
							base64Images = append(base64Images, imgURL)
						} else {
							base64Images = append(base64Images, base64Img)
						}
					}
					if len(base64Images) > 0 {
						opts = append(opts, video.WithReferenceImages(base64Images))
					}
					if len(referenceVideos) > 0 {
						opts = append(opts, video.WithReferenceVideos(referenceVideos))
					}
					if len(referenceVoices) > 0 {
						opts = append(opts, video.WithReferenceVoices(referenceVoices))
					}
				}
			}
		}
	}

	// 鏋勯€爄mageURL鍙傛暟锛堝崟鍥炬ā寮忎娇鐢紝鍏朵粬妯″紡浼犵┖瀛楃涓诧級
	// 濡傛灉鏄湰鍦板浘鐗囷紝杞崲涓篵ase64
	imageURL := ""
	if videoGen.ImageURL != nil {
		if isVideoReferenceURL(*videoGen.ImageURL) {
			imageURL = s.prepareVideoReferenceURL(*videoGen.ImageURL)
		} else {
			base64Image, err := s.convertImageToBase64(*videoGen.ImageURL)
			if err != nil {
				s.log.Warnw("Failed to convert image to base64, using original URL", "error", err)
				imageURL = *videoGen.ImageURL
			} else {
				imageURL = base64Image
			}
		}
	}

	prompt := videoGen.Prompt

	// Pick the matching constraint prompt for the active reference mode.
	referenceMode := "single" // 榛樿鍗曞浘妯″紡
	if videoGen.ReferenceMode != nil {
		referenceMode = *videoGen.ReferenceMode
	}

	if referenceMode == "single" && videoGen.ImageGenID != nil {
		var imageGen models.ImageGeneration
		if err := s.db.First(&imageGen, *videoGen.ImageGenID).Error; err == nil {
			// 濡傛灉鍥剧墖鐨刦rame_type鏄痑ction锛屼娇鐢ㄥ姩浣滃簭鍒楃害鏉熸彁绀鸿瘝
			if imageGen.FrameType != nil && *imageGen.FrameType == "action" {
				referenceMode = "action_sequence"
				s.log.Infow("Detected action sequence image in single mode",
					"id", videoGenID,
					"image_gen_id", *videoGen.ImageGenID,
					"frame_type", *imageGen.FrameType)
			}
		}
	}

	constraintPrompt := s.promptI18n.GetVideoConstraintPrompt(referenceMode)
	if constraintPrompt != "" {
		prompt = constraintPrompt + "\n\n" + prompt
		s.log.Infow("Added constraint prompt to video generation",
			"id", videoGenID,
			"reference_mode", referenceMode,
			"constraint_prompt_length", len(constraintPrompt))
	}

	// 鎵撳嵃瀹屾暣鐨勬彁绀鸿瘝淇℃伅
	s.log.Infow("Video generation prompts",
		"id", videoGenID,
		"user_prompt", videoGen.Prompt,
		"constraint_prompt", constraintPrompt,
		"final_prompt", prompt)

	result, err := client.GenerateVideo(imageURL, prompt, opts...)
	if err != nil {
		s.log.Errorw("Video generation API call failed", "error", err, "id", videoGenID)
		s.updateVideoGenError(videoGenID, err.Error())
		return
	}

	recordedUsage := usage.TokenUsage{}
	if videoGen.BillingRefID != nil {
		initialUsage := client.GetLastUsage()
		if hasTokenUsage(initialUsage) {
			if err := s.billingService.RecordAIUsage(*videoGen.BillingRefID, initialUsage); err != nil {
				s.log.Warnw("Failed to record video token usage", "video_generation_id", videoGenID, "error", err)
			} else {
				recordedUsage = initialUsage
			}
		}
	}

	// CRITICAL FIX: Validate TaskID before starting polling goroutine
	// Empty TaskID would cause polling to fail silently or cause issues
	if result.TaskID != "" {
		s.db.Model(&videoGen).Updates(map[string]interface{}{
			"task_id": result.TaskID,
			"status":  models.VideoStatusProcessing,
		})
		payload := VideoPollStatusJobPayload{
			VideoGenerationID: videoGenID,
			TaskID:            result.TaskID,
			RecordedUsage:     recordedUsage,
			Attempt:           0,
		}
		if err := s.dispatchVideoPollStatus(payload, videoPollInterval); err != nil {
			s.log.Warnw("Failed to dispatch delayed video poll through task bus, fallback to local runner", "error", err, "id", videoGenID, "task_id", result.TaskID)
			s.runner.Submit("video.poll_task_status", func() {
				s.pollTaskStatus(videoGenID, result.TaskID, videoGen.Provider, videoGen.Model, recordedUsage)
			})
		}
		return
	}

	if result.VideoURL != "" {
		s.completeVideoGeneration(videoGenID, result.VideoURL, &result.Duration, &result.Width, &result.Height, nil)
		return
	}

	s.updateVideoGenError(videoGenID, "no task ID or video URL returned")
}

func (s *VideoGenerationService) pollTaskStatus(videoGenID uint, taskID string, provider string, model string, recordedUsage usage.TokenUsage) {
	// CRITICAL FIX: Validate taskID parameter to prevent invalid API calls
	// Empty taskID would cause unnecessary API calls and potential errors
	if taskID == "" {
		s.log.Errorw("Invalid empty taskID for polling", "video_gen_id", videoGenID)
		s.updateVideoGenError(videoGenID, "invalid task ID for polling")
		return
	}

	var initial models.VideoGeneration
	if err := s.db.First(&initial, videoGenID).Error; err != nil {
		s.log.Errorw("Failed to load video generation for polling", "error", err, "id", videoGenID)
		return
	}

	client, err := s.getVideoClient(initial.UserID, provider, model)
	if err != nil {
		s.log.Errorw("Failed to get video client for polling", "error", err)
		s.updateVideoGenError(videoGenID, "failed to get video client")
		return
	}

	for attempt := 0; attempt < videoPollMaxAttempts; attempt++ {
		// Sleep before each poll attempt to avoid overwhelming the API
		// First iteration sleeps before the first check (after 0 attempts)
		time.Sleep(videoPollInterval)

		var videoGen models.VideoGeneration
		if err := s.db.First(&videoGen, videoGenID).Error; err != nil {
			s.log.Errorw("Failed to load video generation", "error", err, "id", videoGenID)
			return
		}

		// CRITICAL FIX: Check if status was manually changed (e.g., cancelled by user)
		// If status is no longer "processing", stop polling to avoid unnecessary API calls
		// This prevents polling when the task has been cancelled or failed externally
		if videoGen.Status != models.VideoStatusProcessing {
			s.log.Infow("Video generation status changed, stopping poll", "id", videoGenID, "status", videoGen.Status)
			return
		}

		// Poll the video generation API for task status
		// Continue polling on transient errors (network issues, temporary API failures)
		// Only stop on permanent errors or task completion
		result, err := client.GetTaskStatus(taskID)
		if err != nil {
			s.log.Errorw("Failed to get task status", "error", err, "task_id", taskID, "attempt", attempt+1)
			// Continue polling on error - might be transient network issue
			// Will eventually timeout after maxAttempts if error persists
			continue
		}

		// Check if task completed successfully
		// CRITICAL FIX: Validate that video URL exists when task is marked as completed
		// Some APIs may mark task as completed but fail to provide the video URL
		if result.Completed {
			if videoGen.BillingRefID != nil && *videoGen.BillingRefID != "" {
				latestUsage := result.Usage
				if !hasTokenUsage(latestUsage) {
					latestUsage = client.GetLastUsage()
				}
				delta := usageDelta(latestUsage, recordedUsage)
				if hasTokenUsage(delta) {
					if err := s.billingService.RecordAIUsage(*videoGen.BillingRefID, delta); err != nil {
						s.log.Warnw("Failed to record video token usage on completion", "video_generation_id", videoGenID, "error", err)
					}
				}
			}
			if result.VideoURL != "" {
				// Successfully completed with video URL - download and update database
				s.completeVideoGeneration(videoGenID, result.VideoURL, &result.Duration, &result.Width, &result.Height, nil)
				return
			}
			// Task marked as completed but no video URL - this is an error condition
			s.updateVideoGenError(videoGenID, "task completed but no video URL")
			return
		}

		// Check if task failed with an error message
		if result.Error != "" {
			s.updateVideoGenError(videoGenID, result.Error)
			return
		}

		// Task still in progress - log and continue polling
		s.log.Infow("Video generation still processing", "id", videoGenID, "task_id", taskID, "attempt", attempt+1)
	}

	// CRITICAL FIX: Handle polling timeout gracefully
	// After maxAttempts (50 minutes), mark task as failed if still not completed
	// This prevents indefinite polling and resource waste
	s.updateVideoGenError(videoGenID, "video generation timeout")
}

func (s *VideoGenerationService) ProcessVideoPollStatus(payload VideoPollStatusJobPayload) {
	if payload.TaskID == "" {
		s.log.Errorw("Invalid empty taskID for delayed polling", "video_gen_id", payload.VideoGenerationID)
		s.updateVideoGenError(payload.VideoGenerationID, "invalid task ID for polling")
		return
	}

	var videoGen models.VideoGeneration
	if err := s.db.First(&videoGen, payload.VideoGenerationID).Error; err != nil {
		s.log.Errorw("Failed to load video generation for delayed polling", "error", err, "id", payload.VideoGenerationID)
		return
	}

	if videoGen.Status != models.VideoStatusProcessing {
		s.log.Infow("Video generation status changed, skipping delayed poll", "id", payload.VideoGenerationID, "status", videoGen.Status)
		return
	}

	if videoGen.TaskID == nil || *videoGen.TaskID == "" {
		s.updateVideoGenError(payload.VideoGenerationID, "missing task ID for polling")
		return
	}

	client, err := s.getVideoClient(videoGen.UserID, videoGen.Provider, videoGen.Model)
	if err != nil {
		s.log.Errorw("Failed to get video client for delayed polling", "error", err, "id", payload.VideoGenerationID)
		s.updateVideoGenError(payload.VideoGenerationID, "failed to get video client")
		return
	}

	result, err := client.GetTaskStatus(payload.TaskID)
	if err != nil {
		s.log.Errorw("Failed to get task status", "error", err, "task_id", payload.TaskID, "attempt", payload.Attempt+1)
		s.requeueVideoPoll(payload)
		return
	}

	if result.Completed {
		if videoGen.BillingRefID != nil && *videoGen.BillingRefID != "" {
			latestUsage := result.Usage
			if !hasTokenUsage(latestUsage) {
				latestUsage = client.GetLastUsage()
			}
			delta := usageDelta(latestUsage, payload.RecordedUsage)
			if hasTokenUsage(delta) {
				if err := s.billingService.RecordAIUsage(*videoGen.BillingRefID, delta); err != nil {
					s.log.Warnw("Failed to record video token usage on completion", "video_generation_id", payload.VideoGenerationID, "error", err)
				}
			}
		}
		if result.VideoURL != "" {
			s.completeVideoGeneration(payload.VideoGenerationID, result.VideoURL, &result.Duration, &result.Width, &result.Height, nil)
			return
		}
		s.updateVideoGenError(payload.VideoGenerationID, "task completed but no video URL")
		return
	}

	if result.Error != "" {
		s.updateVideoGenError(payload.VideoGenerationID, result.Error)
		return
	}

	s.log.Infow("Video generation still processing, scheduling next delayed poll", "id", payload.VideoGenerationID, "attempt", payload.Attempt+1)
	s.requeueVideoPoll(payload)
}

func (s *VideoGenerationService) requeueVideoPoll(payload VideoPollStatusJobPayload) {
	if payload.Attempt+1 >= videoPollMaxAttempts {
		s.updateVideoGenError(payload.VideoGenerationID, "video generation timeout")
		return
	}

	nextPayload := payload
	nextPayload.Attempt++
	if err := s.dispatchVideoPollStatus(nextPayload, videoPollInterval); err != nil {
		s.log.Warnw("Failed to dispatch delayed video poll through task bus, fallback to local runner", "error", err, "id", payload.VideoGenerationID, "task_id", payload.TaskID)
		s.runner.Submit("video.poll_task_status", func() {
			var current models.VideoGeneration
			if dbErr := s.db.First(&current, payload.VideoGenerationID).Error; dbErr != nil {
				s.log.Errorw("Failed to load video generation for local poll fallback", "error", dbErr, "id", payload.VideoGenerationID)
				return
			}
			s.pollTaskStatus(payload.VideoGenerationID, payload.TaskID, current.Provider, current.Model, payload.RecordedUsage)
		})
	}
}

func (s *VideoGenerationService) completeVideoGeneration(videoGenID uint, videoURL string, duration *int, width *int, height *int, firstFrameURL *string) {
	var localVideoPath *string

	// 涓嬭浇瑙嗛鍒版湰鍦板瓨鍌ㄥ苟淇濆瓨鐩稿璺緞鍒版暟鎹簱
	if s.localStorage != nil && videoURL != "" {
		downloadResult, err := s.localStorage.DownloadFromURLWithPath(videoURL, "videos")
		if err != nil {
			s.log.Warnw("Failed to download video to local storage",
				"error", err,
				"id", videoGenID,
				"original_url", videoURL)
		} else {
			localVideoPath = &downloadResult.RelativePath
			s.log.Infow("Video downloaded to local storage",
				"id", videoGenID,
				"original_url", videoURL,
				"local_path", downloadResult.RelativePath)
		}
	}

	// 濡傛灉瑙嗛宸蹭笅杞藉埌鏈湴锛屾帰娴嬬湡瀹炴椂闀?	// 鐗瑰埆鏄綋 AI 鏈嶅姟杩斿洖鐨?duration 涓?0 鎴?nil 鏃讹紝蹇呴』鎺㈡祴
	shouldProbe := localVideoPath != nil && s.ffmpeg != nil && (duration == nil || *duration == 0)
	if shouldProbe {
		absPath := s.localStorage.GetAbsolutePath(*localVideoPath)
		if probedDuration, err := s.ffmpeg.GetVideoDuration(absPath); err == nil {
			// 杞崲涓烘暣鏁扮锛堝悜涓婂彇鏁达級
			durationInt := int(probedDuration + 0.5)
			duration = &durationInt
			s.log.Infow("Probed video duration (was 0 or nil)",
				"id", videoGenID,
				"duration_seconds", durationInt,
				"duration_float", probedDuration)
		} else {
			s.log.Errorw("Failed to probe video duration, duration will be 0",
				"error", err,
				"id", videoGenID,
				"local_path", *localVideoPath)
		}
	} else if localVideoPath != nil && s.ffmpeg != nil && duration != nil && *duration > 0 {
		// 鍗充娇鏈?duration锛屼篃楠岃瘉涓€涓嬶紙鍙€夛級
		absPath := s.localStorage.GetAbsolutePath(*localVideoPath)
		if probedDuration, err := s.ffmpeg.GetVideoDuration(absPath); err == nil {
			durationInt := int(probedDuration + 0.5)
			if durationInt != *duration {
				s.log.Warnw("Probed duration differs from provided duration",
					"id", videoGenID,
					"provided", *duration,
					"probed", durationInt)
				duration = &durationInt
			}
		}
	}

	if firstFrameURL != nil && *firstFrameURL != "" && s.localStorage != nil {
		_, err := s.localStorage.DownloadFromURL(*firstFrameURL, "video_frames")
		if err != nil {
			s.log.Warnw("Failed to download first frame to local storage",
				"error", err,
				"id", videoGenID,
				"original_url", *firstFrameURL)
		} else {
			s.log.Infow("First frame downloaded to local storage for caching",
				"id", videoGenID,
				"original_url", *firstFrameURL)
		}
	}

	updates := map[string]interface{}{
		"status":     models.VideoStatusCompleted,
		"video_url":  videoURL,
		"local_path": localVideoPath,
	}
	if duration != nil && *duration > 0 {
		updates["duration"] = *duration
	}
	if width != nil {
		updates["width"] = *width
	}
	if height != nil {
		updates["height"] = *height
	}
	if firstFrameURL != nil {
		updates["first_frame_url"] = *firstFrameURL
	}

	if err := s.db.Model(&models.VideoGeneration{}).Where("id = ?", videoGenID).Updates(updates).Error; err != nil {
		s.log.Errorw("Failed to update video generation", "error", err, "id", videoGenID)
		return
	}

	var videoGen models.VideoGeneration
	if err := s.db.First(&videoGen, videoGenID).Error; err == nil {
		if videoGen.StoryboardID != nil {
			// 鏇存柊 Storyboard 鐨?video_url 鍜?duration
			storyboardUpdates := map[string]interface{}{
				"video_url": videoURL,
			}
			if duration != nil && *duration > 0 {
				storyboardUpdates["duration"] = *duration
			}
			if err := s.db.Model(&models.Storyboard{}).Where("id = ?", *videoGen.StoryboardID).Updates(storyboardUpdates).Error; err != nil {
				s.log.Warnw("Failed to update storyboard", "storyboard_id", *videoGen.StoryboardID, "error", err)
			} else {
				s.log.Infow("Updated storyboard with video info", "storyboard_id", *videoGen.StoryboardID, "duration", duration)
			}
		}
	}

	s.log.Infow("Video generation completed", "id", videoGenID, "url", videoURL, "duration", duration)
}

func (s *VideoGenerationService) updateVideoGenError(videoGenID uint, errorMsg string) {
	var videoGen models.VideoGeneration
	if err := s.db.First(&videoGen, videoGenID).Error; err != nil {
		s.log.Errorw("Failed to load video generation for error update", "error", err, "id", videoGenID)
		return
	}

	if err := s.db.Model(&models.VideoGeneration{}).Where("id = ?", videoGenID).Updates(map[string]interface{}{
		"status":    models.VideoStatusFailed,
		"error_msg": normalizeVideoGenerationError(errorMsg),
	}).Error; err != nil {
		s.log.Errorw("Failed to update video generation error", "error", err, "id", videoGenID)
	}

	// Refund reserved credits (idempotent) if this generation was billed.
	if videoGen.BillingRefID != nil && *videoGen.BillingRefID != "" {
		if err := s.billingService.RefundAI(*videoGen.BillingRefID); err != nil {
			s.log.Warnw("Failed to refund video generation billing", "error", err, "billing_ref_id", *videoGen.BillingRefID, "id", videoGenID)
		}
	}
}

func normalizeVideoGenerationError(errorMsg string) string {
	trimmed := strings.TrimSpace(errorMsg)
	lowered := strings.ToLower(trimmed)
	if strings.Contains(lowered, "inappropriate content") ||
		strings.Contains(lowered, "sensitive content") ||
		strings.Contains(lowered, "content policy") ||
		strings.Contains(lowered, "risk control") {
		return "生成结果触发了供应商内容安全拦截。请调整提示词或参考图，避免血腥、暴力、色情、未成年人、真实人物敏感描写等内容后重试。原始错误：" + trimmed
	}
	return trimmed
}

func (s *VideoGenerationService) getVideoClient(userID uint, provider string, modelName string) (video.VideoClient, error) {
	// 鏍规嵁妯″瀷鍚嶇О鑾峰彇AI閰嶇疆
	var config *models.AIServiceConfig
	var err error

	if modelName != "" {
		config, err = s.aiService.GetConfigForModel("video", modelName, userID)
		if err != nil {
			s.log.Warnw("Failed to get config for model, using default", "model", modelName, "error", err)
			config, err = s.aiService.GetDefaultConfig("video", userID)
			if err != nil {
				return nil, fmt.Errorf("no video AI config found: %w", err)
			}
		}
	} else {
		config, err = s.aiService.GetDefaultConfig("video", userID)
		if err != nil {
			return nil, fmt.Errorf("no video AI config found: %w", err)
		}
	}

	baseURL := config.BaseURL
	apiKey := config.APIKey
	model := modelName
	if model == "" && len(config.Model) > 0 {
		model = config.Model[0]
	}

	// 鏍规嵁閰嶇疆涓殑 provider 鍒涘缓瀵瑰簲鐨勫鎴风
	var endpoint string
	var queryEndpoint string

	switch config.Provider {
	case "chatfire":
		endpoint = "/video/generations"
		queryEndpoint = "/video/task/{taskId}"
		return video.NewChatfireClient(baseURL, apiKey, model, endpoint, queryEndpoint), nil
	case "aliyun", "dashscope", "happyhorse":
		return video.NewAliyunWanxClient(baseURL, apiKey, model, config.Endpoint, config.QueryEndpoint), nil
	case "doubao", "volcengine", "volces":
		endpoint = "/contents/generations/tasks"
		queryEndpoint = "/contents/generations/tasks/{taskId}"
		return video.NewVolcesArkClient(baseURL, apiKey, model, endpoint, queryEndpoint), nil
	case "openai":
		// OpenAI-compatible providers may override create/query paths and response fields.
		return video.NewOpenAISoraClient(baseURL, apiKey, model, config.Endpoint, config.QueryEndpoint), nil
	case "runway":
		return video.NewRunwayClient(baseURL, apiKey, model), nil
	case "pika":
		return video.NewPikaClient(baseURL, apiKey, model), nil
	case "minimax":
		return video.NewMinimaxClient(baseURL, apiKey, model), nil
	default:
		return nil, fmt.Errorf("unsupported video provider: %s", provider)
	}
}

func (s *VideoGenerationService) RecoverPendingTasks() {
	var pendingVideos []models.VideoGeneration
	// Query for pending tasks with non-empty task_id
	// Note: Using IS NOT NULL and != '' to ensure we only get valid task IDs
	if err := s.db.Where("status = ? AND task_id IS NOT NULL AND task_id != ''", models.VideoStatusProcessing).Find(&pendingVideos).Error; err != nil {
		s.log.Errorw("Failed to load pending video tasks", "error", err)
		return
	}

	s.log.Infow("Recovering pending video generation tasks", "count", len(pendingVideos))

	for _, videoGen := range pendingVideos {
		// CRITICAL FIX: Check for nil TaskID before dereferencing to prevent panic
		// Even though we filter for non-empty task_id, GORM might still return nil pointers
		// This nil check prevents a potential runtime panic
		if videoGen.TaskID == nil || *videoGen.TaskID == "" {
			s.log.Warnw("Skipping video generation with nil or empty TaskID", "id", videoGen.ID)
			continue
		}

		payload := VideoPollStatusJobPayload{
			VideoGenerationID: videoGen.ID,
			TaskID:            *videoGen.TaskID,
			RecordedUsage:     usage.TokenUsage{},
			Attempt:           0,
		}
		if err := s.dispatchVideoPollStatus(payload, videoPollInterval); err != nil {
			s.log.Warnw("Failed to dispatch recovered video poll through task bus, fallback to local runner", "error", err, "id", videoGen.ID, "task_id", *videoGen.TaskID)
			videoGenCopy := videoGen
			s.runner.Submit("video.recover_poll_task_status", func() {
				s.pollTaskStatus(videoGenCopy.ID, *videoGenCopy.TaskID, videoGenCopy.Provider, videoGenCopy.Model, usage.TokenUsage{})
			})
		}
	}
}

func usageDelta(latest usage.TokenUsage, recorded usage.TokenUsage) usage.TokenUsage {
	delta := usage.TokenUsage{
		PromptTokens:     latest.PromptTokens - recorded.PromptTokens,
		CompletionTokens: latest.CompletionTokens - recorded.CompletionTokens,
		TotalTokens:      latest.TotalTokens - recorded.TotalTokens,
	}

	if delta.PromptTokens < 0 {
		delta.PromptTokens = 0
	}
	if delta.CompletionTokens < 0 {
		delta.CompletionTokens = 0
	}
	if delta.TotalTokens < 0 {
		delta.TotalTokens = 0
	}

	return delta
}

func (s *VideoGenerationService) GetVideoGeneration(userID uint, id uint) (*models.VideoGeneration, error) {
	var videoGen models.VideoGeneration
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&videoGen).Error; err != nil {
		return nil, err
	}
	return &videoGen, nil
}

func (s *VideoGenerationService) ListVideoGenerations(userID uint, dramaID *uint, storyboardID *uint, status string, limit int, offset int) ([]*models.VideoGeneration, int64, error) {
	var videos []*models.VideoGeneration
	var total int64

	query := s.db.Model(&models.VideoGeneration{}).Where("user_id = ?", userID)

	if dramaID != nil {
		query = query.Where("drama_id = ?", *dramaID)
	}
	if storyboardID != nil {
		query = query.Where("storyboard_id = ?", *storyboardID)
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&videos).Error; err != nil {
		return nil, 0, err
	}

	return videos, total, nil
}

func (s *VideoGenerationService) GenerateVideoFromImage(userID uint, imageGenID uint) (*models.VideoGeneration, error) {
	var imageGen models.ImageGeneration
	if err := s.db.Where("id = ? AND user_id = ?", imageGenID, userID).First(&imageGen).Error; err != nil {
		return nil, fmt.Errorf("image generation not found")
	}

	if imageGen.Status != models.ImageStatusCompleted || imageGen.ImageURL == nil {
		return nil, fmt.Errorf("image is not ready")
	}

	var duration *int
	if imageGen.StoryboardID != nil {
		var storyboard models.Storyboard
		if err := s.db.Where("id = ?", *imageGen.StoryboardID).First(&storyboard).Error; err == nil {
			duration = &storyboard.Duration
			s.log.Infow("Using storyboard duration for video generation",
				"storyboard_id", *imageGen.StoryboardID,
				"duration", storyboard.Duration)
		}
	}

	req := &GenerateVideoRequest{
		DramaID:      "",
		StoryboardID: imageGen.StoryboardID,
		ImageGenID:   &imageGenID,
		ImageURL:     *imageGen.ImageURL,
		Prompt:       imageGen.Prompt,
		Provider:     "doubao",
		Duration:     duration,
	}
	if imageGen.DramaID == nil {
		return nil, fmt.Errorf("image generation is not bound to a drama")
	}
	req.DramaID = fmt.Sprintf("%d", *imageGen.DramaID)

	return s.GenerateVideo(userID, req)
}

func (s *VideoGenerationService) BatchGenerateVideosForEpisode(userID uint, episodeID string) ([]*models.VideoGeneration, error) {
	var episode models.Episode
	if err := s.db.Preload("Storyboards").Where("id = ? AND user_id = ?", episodeID, userID).First(&episode).Error; err != nil {
		return nil, fmt.Errorf("episode not found")
	}

	var results []*models.VideoGeneration
	for _, storyboard := range episode.Storyboards {
		if storyboard.ImagePrompt == nil {
			continue
		}

		var imageGen models.ImageGeneration
		if err := s.db.Where("storyboard_id = ? AND status = ?", storyboard.ID, models.ImageStatusCompleted).
			Order("created_at DESC").First(&imageGen).Error; err != nil {
			s.log.Warnw("No completed image for storyboard", "storyboard_id", storyboard.ID)
			continue
		}

		videoGen, err := s.GenerateVideoFromImage(userID, imageGen.ID)
		if err != nil {
			s.log.Errorw("Failed to generate video", "storyboard_id", storyboard.ID, "error", err)
			continue
		}

		results = append(results, videoGen)
	}

	return results, nil
}

func (s *VideoGenerationService) DeleteVideoGeneration(userID uint, id uint) error {
	return s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.VideoGeneration{}).Error
}

func (s *VideoGenerationService) prepareVideoReferenceURL(rawURL string) string {
	if s.localStorage == nil {
		return rawURL
	}
	normalized := strings.ToLower(strings.TrimSpace(rawURL))
	if strings.HasPrefix(normalized, "http://") ||
		strings.HasPrefix(normalized, "https://") ||
		strings.HasPrefix(normalized, "data:") {
		return rawURL
	}
	relativePath := staticRelativePath(rawURL)
	if relativePath == "" {
		return rawURL
	}
	return s.localStorage.GetURL(relativePath)
}

func staticRelativePath(rawURL string) string {
	if strings.Contains(rawURL, "/static/") {
		parts := strings.Split(rawURL, "/static/")
		if len(parts) == 2 {
			return strings.TrimLeft(parts[1], "/")
		}
	}
	if strings.HasPrefix(rawURL, "static/") {
		return strings.TrimPrefix(rawURL, "static/")
	}
	if !strings.HasPrefix(rawURL, "http://") &&
		!strings.HasPrefix(rawURL, "https://") &&
		!strings.HasPrefix(rawURL, "data:") &&
		!strings.HasPrefix(rawURL, "file://") {
		return strings.TrimLeft(rawURL, "/")
	}
	return ""
}

// convertImageToBase64 灏嗗浘鐗囪浆鎹负base64鏍煎紡
// 浼樺厛浣跨敤鏈湴瀛樺偍鐨勫浘鐗囷紝濡傛灉娌℃湁鍒欎娇鐢║RL
func (s *VideoGenerationService) convertImageToBase64(imageURL string) (string, error) {
	// If the caller already provided a data URI, keep it only when it is safely below the provider limit.
	if strings.HasPrefix(imageURL, "data:") {
		if len(imageURL) > maxVideoReferenceImageDataURIBytes {
			return "", fmt.Errorf("reference image data is too large, please upload a smaller image")
		}
		return imageURL, nil
	}

	// Prefer local storage so reference images uploaded through this app can be encoded with a size guard.
	if s.localStorage != nil {
		relativePath := staticRelativePath(imageURL)
		if relativePath != "" {
			absPath := s.localStorage.GetAbsolutePath(relativePath)

			base64Str, err := utils.ImageToBase64WithLimit(absPath, maxVideoReferenceImageDataURIBytes)
			if err == nil {
				s.log.Infow("Converted local image to bounded base64", "path", relativePath, "encoded_bytes", len(base64Str))
				return base64Str, nil
			}
			s.log.Warnw("Failed to convert local image to base64, will try URL", "error", err, "path", absPath)
		}
	}

	// If local loading fails or the image is remote, download and encode it with the same size guard.
	base64Str, err := utils.ImageToBase64WithLimit(imageURL, maxVideoReferenceImageDataURIBytes)
	if err != nil {
		return "", fmt.Errorf("failed to convert image to base64: %w", err)
	}

	urlLen := len(imageURL)
	if urlLen > 50 {
		urlLen = 50
	}
	s.log.Infow("Converted remote image to base64", "url", imageURL[:urlLen])
	return base64Str, nil
}
