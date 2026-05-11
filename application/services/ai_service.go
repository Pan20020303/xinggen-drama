package services

import (
	"errors"
	"fmt"

	"github.com/drama-generator/backend/domain/models"
	"github.com/drama-generator/backend/pkg/ai"
	"github.com/drama-generator/backend/pkg/logger"
	"gorm.io/gorm"
)

type AIService struct {
	db  *gorm.DB
	log *logger.Logger
}

func NewAIService(db *gorm.DB, log *logger.Logger) *AIService {
	return &AIService{
		db:  db,
		log: log,
	}
}

type CreateAIConfigRequest struct {
	ServiceType          string            `json:"service_type" binding:"required,oneof=text image video"`
	Name                 string            `json:"name" binding:"required,min=1,max=100"`
	Provider             string            `json:"provider" binding:"required"`
	BaseURL              string            `json:"base_url" binding:"required,url"`
	APIKey               string            `json:"api_key" binding:"required"`
	Model                models.ModelField `json:"model" binding:"required"`
	CreditCost           int               `json:"credit_cost"`
	TokenPricePerMillion float64           `json:"token_price_per_million"`
	Endpoint             string            `json:"endpoint"`
	QueryEndpoint        string            `json:"query_endpoint"`
	Priority             int               `json:"priority"`
	IsDefault            bool              `json:"is_default"`
	Settings             string            `json:"settings"`
}

type UpdateAIConfigRequest struct {
	Name                 string             `json:"name" binding:"omitempty,min=1,max=100"`
	Provider             string             `json:"provider"`
	BaseURL              string             `json:"base_url" binding:"omitempty,url"`
	APIKey               string             `json:"api_key"`
	Model                *models.ModelField `json:"model"`
	CreditCost           *int               `json:"credit_cost"`
	TokenPricePerMillion *float64           `json:"token_price_per_million"`
	Endpoint             string             `json:"endpoint"`
	QueryEndpoint        string             `json:"query_endpoint"`
	Priority             *int               `json:"priority"`
	IsDefault            bool               `json:"is_default"`
	IsActive             bool               `json:"is_active"`
	Settings             string             `json:"settings"`
}

type TestConnectionRequest struct {
	BaseURL  string            `json:"base_url" binding:"required,url"`
	APIKey   string            `json:"api_key" binding:"required"`
	Model    models.ModelField `json:"model" binding:"required"`
	Provider string            `json:"provider"`
	Endpoint string            `json:"endpoint"`
}

func (s *AIService) CreateConfig(req *CreateAIConfigRequest, userIDs ...uint) (*models.AIServiceConfig, error) {
	userID := uint(0)
	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	if len(req.Model) != 1 {
		return nil, errors.New("exactly one model is required per config")
	}
	if req.CreditCost < 0 {
		return nil, errors.New("credit_cost must be >= 0")
	}
	if req.TokenPricePerMillion < 0 {
		return nil, errors.New("token_price_per_million must be >= 0")
	}
	// 根据 provider 和 service_type 自动设置 endpoint
	endpoint := req.Endpoint
	queryEndpoint := req.QueryEndpoint

	if endpoint == "" {
		switch req.Provider {
		case "gemini", "google":
			if req.ServiceType == "text" {
				endpoint = "/v1beta/models/{model}:generateContent"
			} else if req.ServiceType == "image" {
				endpoint = "/v1beta/models/{model}:generateContent"
			}
		case "openai":
			if req.ServiceType == "text" {
				endpoint = "/chat/completions"
			} else if req.ServiceType == "image" {
				endpoint = "/images/generations"
			} else if req.ServiceType == "video" {
				endpoint = "/videos"
				if queryEndpoint == "" {
					queryEndpoint = "/videos/{taskId}"
				}
			}
		case "aliyun", "dashscope", "happyhorse":
			if req.ServiceType == "video" {
				endpoint = "/services/aigc/video-generation/video-synthesis"
				if queryEndpoint == "" {
					queryEndpoint = "/tasks/{task_id}"
				}
			}
		case "chatfire":
			if req.ServiceType == "text" {
				endpoint = "/chat/completions"
			} else if req.ServiceType == "image" {
				endpoint = "/images/generations"
			} else if req.ServiceType == "video" {
				endpoint = "/video/generations"
				if queryEndpoint == "" {
					queryEndpoint = "/video/task/{taskId}"
				}
			}
		case "doubao", "volcengine", "volces":
			if req.ServiceType == "text" {
				endpoint = "/chat/completions"
			} else if req.ServiceType == "image" {
				endpoint = "/images/generations"
			} else if req.ServiceType == "video" {
				endpoint = "/contents/generations/tasks"
				if queryEndpoint == "" {
					queryEndpoint = "/generations/tasks/{taskId}"
				}
			}
		default:
			// 默认使用 OpenAI 格式
			if req.ServiceType == "text" {
				endpoint = "/chat/completions"
			} else if req.ServiceType == "image" {
				endpoint = "/images/generations"
			}
		}
	}

	config := &models.AIServiceConfig{
		UserID:      userID,
		ServiceType: req.ServiceType,
		Name:        req.Name,
		Provider:    req.Provider,
		BaseURL:     req.BaseURL,
		APIKey:      req.APIKey,
		Model:       req.Model,
		// Pricing is platform-defined. User configs can change provider/key/model, but not per-call pricing.
		CreditCost: func() int {
			if userID == 0 {
				return req.CreditCost
			}
			return 0
		}(),
		TokenPricePerMillion: func() float64 {
			if userID == 0 {
				return req.TokenPricePerMillion
			}
			return 0
		}(),
		Endpoint:      endpoint,
		QueryEndpoint: queryEndpoint,
		Priority:      req.Priority,
		IsDefault:     req.IsDefault,
		IsActive:      true,
		Settings:      req.Settings,
	}

	if err := s.db.Create(config).Error; err != nil {
		s.log.Errorw("Failed to create AI config", "error", err)
		return nil, err
	}

	s.log.Infow("AI config created", "config_id", config.ID, "provider", req.Provider, "endpoint", endpoint)
	return config, nil
}

func (s *AIService) GetConfig(configID uint, userIDs ...uint) (*models.AIServiceConfig, error) {
	userID := uint(0)
	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	var config models.AIServiceConfig
	query := s.db.Where("id = ?", configID)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	err := query.First(&config).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("config not found")
		}
		return nil, err
	}
	return &config, nil
}

func (s *AIService) ListConfigs(serviceType string, userIDs ...uint) ([]models.AIServiceConfig, error) {
	userID := uint(0)
	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	var configs []models.AIServiceConfig
	query := s.db
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}

	if serviceType != "" {
		query = query.Where("service_type = ?", serviceType)
	}

	err := query.Order("priority DESC, created_at DESC").Find(&configs).Error
	if err != nil {
		s.log.Errorw("Failed to list AI configs", "error", err)
		return nil, err
	}

	return configs, nil
}

// ListPlatformConfigs returns only platform-level configs (user_id = 0).
func (s *AIService) ListPlatformConfigs(serviceType string) ([]models.AIServiceConfig, error) {
	var configs []models.AIServiceConfig
	query := s.db.Where("user_id = ?", 0)
	if serviceType != "" {
		query = query.Where("service_type = ?", serviceType)
	}
	if err := query.Order("priority DESC, created_at DESC").Find(&configs).Error; err != nil {
		s.log.Errorw("Failed to list platform AI configs", "error", err)
		return nil, err
	}
	return configs, nil
}

func (s *AIService) GetPlatformConfig(configID uint) (*models.AIServiceConfig, error) {
	var cfg models.AIServiceConfig
	if err := s.db.Where("id = ? AND user_id = ?", configID, 0).First(&cfg).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("config not found")
		}
		return nil, err
	}
	return &cfg, nil
}

func (s *AIService) UpdatePlatformConfig(configID uint, req *UpdateAIConfigRequest) (*models.AIServiceConfig, error) {
	// Reuse UpdateConfig update logic but enforce platform scope filter.
	var config models.AIServiceConfig
	if err := s.db.Where("id = ? AND user_id = ?", configID, 0).First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("config not found")
		}
		return nil, err
	}

	tx := s.db.Begin()

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Provider != "" {
		updates["provider"] = req.Provider
	}
	if req.BaseURL != "" {
		updates["base_url"] = req.BaseURL
	}
	if req.APIKey != "" {
		updates["api_key"] = req.APIKey
	}
	if req.Model != nil && len(*req.Model) > 0 {
		if len(*req.Model) != 1 {
			tx.Rollback()
			return nil, errors.New("exactly one model is required per config")
		}
		updates["model"] = *req.Model
	}
	if req.CreditCost != nil {
		if *req.CreditCost < 0 {
			tx.Rollback()
			return nil, errors.New("credit_cost must be >= 0")
		}
		updates["credit_cost"] = *req.CreditCost
	}
	if req.TokenPricePerMillion != nil {
		if *req.TokenPricePerMillion < 0 {
			tx.Rollback()
			return nil, errors.New("token_price_per_million must be >= 0")
		}
		updates["token_price_per_million"] = *req.TokenPricePerMillion
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}

	// endpoint logic mirrors UpdateConfig
	if req.Provider != "" && req.Endpoint == "" {
		provider := req.Provider
		serviceType := config.ServiceType

		switch provider {
		case "gemini", "google":
			if serviceType == "text" || serviceType == "image" {
				updates["endpoint"] = "/v1beta/models/{model}:generateContent"
			}
		case "openai":
			if serviceType == "text" {
				updates["endpoint"] = "/chat/completions"
			} else if serviceType == "image" {
				updates["endpoint"] = "/images/generations"
			} else if serviceType == "video" {
				updates["endpoint"] = "/videos"
				updates["query_endpoint"] = "/videos/{taskId}"
			}
		case "aliyun", "dashscope", "happyhorse":
			if serviceType == "video" {
				updates["endpoint"] = "/services/aigc/video-generation/video-synthesis"
				updates["query_endpoint"] = "/tasks/{task_id}"
			}
		case "chatfire":
			if serviceType == "text" {
				updates["endpoint"] = "/chat/completions"
			} else if serviceType == "image" {
				updates["endpoint"] = "/images/generations"
			} else if serviceType == "video" {
				updates["endpoint"] = "/video/generations"
				updates["query_endpoint"] = "/video/task/{taskId}"
			}
		case "doubao", "volcengine", "volces":
			if serviceType == "text" {
				updates["endpoint"] = "/chat/completions"
			} else if serviceType == "image" {
				updates["endpoint"] = "/images/generations"
			} else if serviceType == "video" {
				updates["endpoint"] = "/contents/generations/tasks"
				updates["query_endpoint"] = "/generations/tasks/{taskId}"
			}
		}
	} else if req.Endpoint != "" {
		updates["endpoint"] = req.Endpoint
	}

	updates["query_endpoint"] = req.QueryEndpoint
	if req.Settings != "" {
		updates["settings"] = req.Settings
	}
	updates["is_default"] = req.IsDefault
	updates["is_active"] = req.IsActive

	if err := tx.Model(&config).Updates(updates).Error; err != nil {
		tx.Rollback()
		s.log.Errorw("Failed to update platform AI config", "error", err)
		return nil, err
	}
	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	s.log.Infow("Platform AI config updated", "config_id", configID)
	// Reload to ensure returned object reflects DB state (Updates doesn't reliably mutate struct).
	var updated models.AIServiceConfig
	if err := s.db.Where("id = ? AND user_id = ?", configID, 0).First(&updated).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *AIService) DeletePlatformConfig(configID uint) error {
	result := s.db.Where("id = ? AND user_id = ?", configID, 0).Delete(&models.AIServiceConfig{})
	if result.Error != nil {
		s.log.Errorw("Failed to delete platform AI config", "error", result.Error)
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("config not found")
	}
	return nil
}

func (s *AIService) UpdateConfig(configID uint, req *UpdateAIConfigRequest, userIDs ...uint) (*models.AIServiceConfig, error) {
	userID := uint(0)
	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	var config models.AIServiceConfig
	query := s.db.Where("id = ?", configID)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	if err := query.First(&config).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("config not found")
		}
		return nil, err
	}

	tx := s.db.Begin()

	// 不再需要is_default独占逻辑

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Provider != "" {
		updates["provider"] = req.Provider
	}
	if req.BaseURL != "" {
		updates["base_url"] = req.BaseURL
	}
	if req.APIKey != "" {
		updates["api_key"] = req.APIKey
	}
	if req.Model != nil && len(*req.Model) > 0 {
		if len(*req.Model) != 1 {
			tx.Rollback()
			return nil, errors.New("exactly one model is required per config")
		}
		updates["model"] = *req.Model
	}
	if req.CreditCost != nil {
		if *req.CreditCost < 0 {
			tx.Rollback()
			return nil, errors.New("credit_cost must be >= 0")
		}
		// Pricing is platform-defined. Ignore credit_cost updates for user configs.
		if config.UserID == 0 {
			updates["credit_cost"] = *req.CreditCost
		}
	}
	if req.TokenPricePerMillion != nil {
		if *req.TokenPricePerMillion < 0 {
			tx.Rollback()
			return nil, errors.New("token_price_per_million must be >= 0")
		}
		if config.UserID == 0 {
			updates["token_price_per_million"] = *req.TokenPricePerMillion
		}
	}
	if req.Priority != nil {
		updates["priority"] = *req.Priority
	}

	// 如果提供了 provider，根据 provider 和 service_type 自动设置 endpoint
	if req.Provider != "" && req.Endpoint == "" {
		provider := req.Provider
		serviceType := config.ServiceType

		switch provider {
		case "gemini", "google":
			if serviceType == "text" || serviceType == "image" {
				updates["endpoint"] = "/v1beta/models/{model}:generateContent"
			}
		case "openai":
			if serviceType == "text" {
				updates["endpoint"] = "/chat/completions"
			} else if serviceType == "image" {
				updates["endpoint"] = "/images/generations"
			} else if serviceType == "video" {
				updates["endpoint"] = "/videos"
				updates["query_endpoint"] = "/videos/{taskId}"
			}
		case "chatfire":
			if serviceType == "text" {
				updates["endpoint"] = "/chat/completions"
			} else if serviceType == "image" {
				updates["endpoint"] = "/images/generations"
			} else if serviceType == "video" {
				updates["endpoint"] = "/video/generations"
				updates["query_endpoint"] = "/video/task/{taskId}"
			}
		case "doubao", "volcengine", "volces":
			if serviceType == "text" {
				updates["endpoint"] = "/chat/completions"
			} else if serviceType == "image" {
				updates["endpoint"] = "/images/generations"
			} else if serviceType == "video" {
				updates["endpoint"] = "/contents/generations/tasks"
				updates["query_endpoint"] = "/generations/tasks/{taskId}"
			}
		}
	} else if req.Endpoint != "" {
		updates["endpoint"] = req.Endpoint
	}

	// 允许清空query_endpoint，所以不检查是否为空
	updates["query_endpoint"] = req.QueryEndpoint
	if req.Settings != "" {
		updates["settings"] = req.Settings
	}
	updates["is_default"] = req.IsDefault
	updates["is_active"] = req.IsActive

	if err := tx.Model(&config).Updates(updates).Error; err != nil {
		tx.Rollback()
		s.log.Errorw("Failed to update AI config", "error", err)
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	s.log.Infow("AI config updated", "config_id", configID)
	// Reload to ensure returned object reflects DB state (Updates doesn't reliably mutate struct).
	var updated models.AIServiceConfig
	q := s.db.Where("id = ?", configID)
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	if err := q.First(&updated).Error; err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *AIService) DeleteConfig(configID uint, userIDs ...uint) error {
	userID := uint(0)
	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	query := s.db.Where("id = ?", configID)
	if userID > 0 {
		query = query.Where("user_id = ?", userID)
	}
	result := query.Delete(&models.AIServiceConfig{})

	if result.Error != nil {
		s.log.Errorw("Failed to delete AI config", "error", result.Error)
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("config not found")
	}

	s.log.Infow("AI config deleted", "config_id", configID)
	return nil
}

func (s *AIService) TestConnection(req *TestConnectionRequest) error {
	s.log.Infow("TestConnection called", "baseURL", req.BaseURL, "provider", req.Provider, "endpoint", req.Endpoint, "modelCount", len(req.Model))

	// 使用第一个模型进行测试
	model := ""
	if len(req.Model) > 0 {
		model = req.Model[0]
	}
	s.log.Infow("Using model for test", "model", model, "provider", req.Provider)

	// 根据 provider 参数选择客户端
	var client ai.AIClient
	var endpoint string

	switch req.Provider {
	case "gemini", "google":
		// Gemini
		s.log.Infow("Using Gemini client", "baseURL", req.BaseURL)
		endpoint = "/v1beta/models/{model}:generateContent"
		client = ai.NewGeminiClient(req.BaseURL, req.APIKey, model, endpoint)
	case "openai", "chatfire", "volcengine", "volces", "doubao":
		// OpenAI 格式（包括 chatfire、火山引擎等）
		s.log.Infow("Using OpenAI-compatible client", "baseURL", req.BaseURL, "provider", req.Provider)
		endpoint = req.Endpoint
		if endpoint == "" {
			endpoint = "/chat/completions"
		}
		client = ai.NewOpenAIClient(req.BaseURL, req.APIKey, model, endpoint)
	default:
		// 默认使用 OpenAI 格式
		s.log.Infow("Using default OpenAI-compatible client", "baseURL", req.BaseURL)
		endpoint = req.Endpoint
		if endpoint == "" {
			endpoint = "/chat/completions"
		}
		client = ai.NewOpenAIClient(req.BaseURL, req.APIKey, model, endpoint)
	}

	s.log.Infow("Calling TestConnection on client", "endpoint", endpoint)
	err := client.TestConnection()
	if err != nil {
		s.log.Errorw("TestConnection failed", "error", err)
	} else {
		s.log.Infow("TestConnection succeeded")
	}
	return err
}

func (s *AIService) GetDefaultConfig(serviceType string, userIDs ...uint) (*models.AIServiceConfig, error) {
	var config models.AIServiceConfig
	userID := uint(0)
	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	// 按优先级降序获取第一个激活的配置
	query := s.db.Where("service_type = ? AND is_active = ?", serviceType, true)
	if userID > 0 {
		query = query.Where("user_id IN ?", []uint{userID, 0})
		// Prefer user-scoped configs when present.
		err := query.Order("user_id DESC, priority DESC, created_at DESC").First(&config).Error
		if err == nil {
			return &config, nil
		}
	} else {
		query = query.Where("user_id = ?", 0)
	}

	err := query.Order("priority DESC, created_at DESC").First(&config).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("no active config found")
		}
		return nil, err
	}

	return &config, nil
}

// GetConfigForModel 根据服务类型和模型名称获取优先级最高的激活配置
func (s *AIService) GetConfigForModel(serviceType string, modelName string, userIDs ...uint) (*models.AIServiceConfig, error) {
	var configs []models.AIServiceConfig
	userID := uint(0)
	if len(userIDs) > 0 {
		userID = userIDs[0]
	}
	query := s.db.Where("service_type = ? AND is_active = ?", serviceType, true)
	if userID > 0 {
		query = query.Where("user_id IN ?", []uint{userID, 0}).Order("user_id DESC, priority DESC, created_at DESC")
	} else {
		query = query.Where("user_id = ?", 0).Order("priority DESC, created_at DESC")
	}
	err := query.Find(&configs).Error

	if err != nil {
		return nil, err
	}

	// 查找包含指定模型的配置
	for _, config := range configs {
		for _, model := range config.Model {
			if model == modelName {
				return &config, nil
			}
		}
	}

	return nil, errors.New("no active config found for model: " + modelName)
}

// GetBillingConfig resolves which AIServiceConfig will be used for a request, and returns the effective model name.
// If modelName is empty, the default config's first model is used.
func (s *AIService) GetBillingConfig(serviceType string, modelName string, userID uint) (*models.AIServiceConfig, string, error) {
	getPositivePlatformPricing := func() (*models.AIServiceConfig, error) {
		var cfg models.AIServiceConfig
		if err := s.db.
			Where("service_type = ? AND user_id = ? AND is_active = ? AND credit_cost > 0", serviceType, 0, true).
			Order("priority DESC, created_at DESC").
			First(&cfg).Error; err != nil {
			return nil, err
		}
		return &cfg, nil
	}

	// Pricing is always platform-defined. User-owned configs can define auth/base_url/etc, but not prices.
	applyPlatformPricing := func(userCfg *models.AIServiceConfig, model string) (*models.AIServiceConfig, error) {
		// Prefer exact per-model platform pricing when available.
		if model != "" {
			if pcfg, perr := s.GetConfigForModel(serviceType, model); perr == nil {
				c := *userCfg
				if pcfg.CreditCost > 0 {
					c.CreditCost = pcfg.CreditCost
					return &c, nil
				}
			}
		}

		// Fallback to any active positive platform pricing for this service type.
		if ppos, perr := getPositivePlatformPricing(); perr == nil {
			c := *userCfg
			c.CreditCost = ppos.CreditCost
			return &c, nil
		}

		// Fallback to platform default pricing for the service type.
		pdef, derr := s.GetDefaultConfig(serviceType /* platform */)
		if derr != nil {
			return nil, derr
		}
		c := *userCfg
		c.CreditCost = pdef.CreditCost
		return &c, nil
	}

	if modelName != "" {
		cfg, err := s.GetConfigForModel(serviceType, modelName, userID)
		if err == nil {
			if cfg.UserID != 0 {
				pcfg, perr := applyPlatformPricing(cfg, modelName)
				if perr != nil {
					return nil, "", perr
				}
				return pcfg, modelName, nil
			}
			return cfg, modelName, nil
		}
	}

	cfg, err := s.GetDefaultConfig(serviceType, userID)
	if err != nil {
		return nil, "", err
	}
	actual := modelName
	if actual == "" && len(cfg.Model) > 0 {
		actual = cfg.Model[0]
	}
	if cfg.UserID != 0 {
		pcfg, perr := applyPlatformPricing(cfg, actual)
		if perr != nil {
			return nil, "", perr
		}
		if pcfg.CreditCost <= 0 {
			s.log.Warnw("billing cost resolved to non-positive value", "service_type", serviceType, "model", actual, "user_id", userID, "credit_cost", pcfg.CreditCost)
		}
		return pcfg, actual, nil
	}

	if cfg.CreditCost <= 0 {
		if ppos, perr := getPositivePlatformPricing(); perr == nil {
			c := *cfg
			c.CreditCost = ppos.CreditCost
			cfg = &c
		}
	}
	if cfg.CreditCost <= 0 {
		s.log.Warnw("billing cost resolved to non-positive value", "service_type", serviceType, "model", actual, "user_id", userID, "credit_cost", cfg.CreditCost)
	}
	return cfg, actual, nil
}

func (s *AIService) GetAIClient(serviceType string) (ai.AIClient, error) {
	config, err := s.GetDefaultConfig(serviceType)
	if err != nil {
		return nil, err
	}

	// 使用第一个模型
	model := ""
	if len(config.Model) > 0 {
		model = config.Model[0]
	}

	// 使用数据库配置中的 endpoint，如果为空则根据 provider 设置默认值
	endpoint := config.Endpoint
	if endpoint == "" {
		switch config.Provider {
		case "gemini", "google":
			endpoint = "/v1beta/models/{model}:generateContent"
		default:
			endpoint = "/chat/completions"
		}
	}

	// 根据 provider 创建对应的客户端
	switch config.Provider {
	case "gemini", "google":
		return ai.NewGeminiClient(config.BaseURL, config.APIKey, model, endpoint), nil
	default:
		// openai, chatfire 等其他厂商都使用 OpenAI 格式
		return ai.NewOpenAIClient(config.BaseURL, config.APIKey, model, endpoint), nil
	}
}

// GetAIClientForModel 根据服务类型和模型名称获取对应的AI客户端
func (s *AIService) GetAIClientForModel(serviceType string, modelName string) (ai.AIClient, error) {
	config, err := s.GetConfigForModel(serviceType, modelName)
	if err != nil {
		return nil, err
	}

	// 使用数据库配置中的 endpoint，如果为空则根据 provider 设置默认值
	endpoint := config.Endpoint
	if endpoint == "" {
		switch config.Provider {
		case "gemini", "google":
			endpoint = "/v1beta/models/{model}:generateContent"
		default:
			endpoint = "/chat/completions"
		}
	}

	// 根据 provider 创建对应的客户端
	switch config.Provider {
	case "gemini", "google":
		return ai.NewGeminiClient(config.BaseURL, config.APIKey, modelName, endpoint), nil
	default:
		// openai, chatfire 等其他厂商都使用 OpenAI 格式
		return ai.NewOpenAIClient(config.BaseURL, config.APIKey, modelName, endpoint), nil
	}
}

// GetAIClientForModelWithUser selects user config first (fallback to platform) and returns an AI client for the model.
func (s *AIService) GetAIClientForModelWithUser(serviceType string, modelName string, userID uint) (ai.AIClient, error) {
	config, err := s.GetConfigForModel(serviceType, modelName, userID)
	if err != nil {
		return nil, err
	}

	endpoint := config.Endpoint
	if endpoint == "" {
		switch config.Provider {
		case "gemini", "google":
			endpoint = "/v1beta/models/{model}:generateContent"
		default:
			endpoint = "/chat/completions"
		}
	}

	switch config.Provider {
	case "gemini", "google":
		return ai.NewGeminiClient(config.BaseURL, config.APIKey, modelName, endpoint), nil
	default:
		return ai.NewOpenAIClient(config.BaseURL, config.APIKey, modelName, endpoint), nil
	}
}

func (s *AIService) GenerateText(prompt string, systemPrompt string, options ...func(*ai.ChatCompletionRequest)) (string, error) {
	client, err := s.GetAIClient("text")
	if err != nil {
		return "", fmt.Errorf("failed to get AI client: %w", err)
	}

	return client.GenerateText(prompt, systemPrompt, options...)
}

// GenerateTextStream 流式生成文本，通过 callback 实时返回生成进度
func (s *AIService) GenerateTextStream(prompt string, systemPrompt string, callback ai.StreamCallback, options ...func(*ai.ChatCompletionRequest)) (string, error) {
	client, err := s.GetAIClient("text")
	if err != nil {
		return "", fmt.Errorf("failed to get AI client: %w", err)
	}

	return client.GenerateTextStream(prompt, systemPrompt, callback, options...)
}

func (s *AIService) GenerateImage(prompt string, size string, n int) ([]string, error) {
	client, err := s.GetAIClient("image")
	if err != nil {
		return nil, fmt.Errorf("failed to get AI client for image: %w", err)
	}

	return client.GenerateImage(prompt, size, n)
}
