package video

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/drama-generator/backend/pkg/usage"
)

type AliyunWanxClient struct {
	BaseURL       string
	APIKey        string
	Model         string
	Endpoint      string
	QueryEndpoint string
	HTTPClient    *http.Client
	lastUsage     usage.TokenUsage
}

type aliyunWanxMedia struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}

type aliyunWanxRequest struct {
	Model string `json:"model"`
	Input struct {
		Prompt string            `json:"prompt,omitempty"`
		Media  []aliyunWanxMedia `json:"media,omitempty"`
	} `json:"input"`
	Parameters struct {
		Resolution   string `json:"resolution,omitempty"`
		Duration     int    `json:"duration,omitempty"`
		Ratio        string `json:"ratio,omitempty"`
		Seed         *int64 `json:"seed,omitempty"`
		Watermark    *bool  `json:"watermark,omitempty"`
		PromptExtend *bool  `json:"prompt_extend,omitempty"`
	} `json:"parameters,omitempty"`
}

type aliyunWanxResponse struct {
	RequestID string `json:"request_id"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	Output    struct {
		TaskID     string `json:"task_id"`
		TaskStatus string `json:"task_status"`
		VideoURL   string `json:"video_url"`
		Code       string `json:"code"`
		Message    string `json:"message"`
	} `json:"output"`
}

func NewAliyunWanxClient(baseURL, apiKey, model, endpoint, queryEndpoint string) *AliyunWanxClient {
	if endpoint == "" {
		endpoint = "/services/aigc/video-generation/video-synthesis"
	}
	if queryEndpoint == "" {
		queryEndpoint = "/tasks/{task_id}"
	}

	return &AliyunWanxClient{
		BaseURL:       normalizeAliyunWanxBaseURL(baseURL),
		APIKey:        apiKey,
		Model:         model,
		Endpoint:      endpoint,
		QueryEndpoint: queryEndpoint,
		HTTPClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

func normalizeAliyunWanxBaseURL(baseURL string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if strings.HasSuffix(base, "/api/v") {
		return base + "1"
	}
	if base == "" {
		return "https://dashscope.aliyuncs.com/api/v1"
	}
	return base
}

func (c *AliyunWanxClient) buildTaskStatusPath(taskID string) string {
	queryPath := c.QueryEndpoint
	switch {
	case strings.Contains(queryPath, "{taskId}"):
		return strings.ReplaceAll(queryPath, "{taskId}", taskID)
	case strings.Contains(queryPath, "{task_id}"):
		return strings.ReplaceAll(queryPath, "{task_id}", taskID)
	default:
		return strings.TrimRight(queryPath, "/") + "/" + taskID
	}
}

func isAliyunWanxR2VModel(model string) bool {
	return strings.Contains(strings.ToLower(strings.TrimSpace(model)), "r2v")
}

func aliyunWanxReferenceMediaType(url string, index int, isR2V bool) string {
	normalized := strings.ToLower(strings.TrimSpace(url))
	isVideo := strings.HasPrefix(normalized, "data:video/") ||
		strings.Contains(normalized, ".mp4") ||
		strings.Contains(normalized, ".mov") ||
		strings.Contains(normalized, ".webm") ||
		strings.Contains(normalized, ".mkv") ||
		strings.Contains(normalized, ".avi")
	if isR2V {
		if isVideo {
			return "reference_video"
		}
		return "reference_image"
	}
	if isVideo {
		return "first_clip"
	}
	if index == 1 {
		return "last_frame"
	}
	return "first_frame"
}

func (c *AliyunWanxClient) GenerateVideo(imageURL, prompt string, opts ...VideoOption) (*VideoResult, error) {
	c.lastUsage = usage.TokenUsage{}

	options := &VideoOptions{
		Duration:    5,
		Resolution:  "1080P",
		AspectRatio: "16:9",
	}
	for _, opt := range opts {
		opt(options)
	}

	model := c.Model
	if options.Model != "" {
		model = options.Model
	}

	reqBody := aliyunWanxRequest{
		Model: model,
	}
	reqBody.Input.Prompt = prompt

	isR2V := isAliyunWanxR2VModel(model)
	if imageURL != "" {
		mediaType := "first_frame"
		if isR2V {
			mediaType = aliyunWanxReferenceMediaType(imageURL, 0, true)
		}
		reqBody.Input.Media = append(reqBody.Input.Media, aliyunWanxMedia{
			Type: mediaType,
			URL:  imageURL,
		})
	}
	if options.FirstFrameURL != "" {
		reqBody.Input.Media = append(reqBody.Input.Media, aliyunWanxMedia{
			Type: "first_frame",
			URL:  options.FirstFrameURL,
		})
	}
	if options.LastFrameURL != "" {
		reqBody.Input.Media = append(reqBody.Input.Media, aliyunWanxMedia{
			Type: "last_frame",
			URL:  options.LastFrameURL,
		})
	}
	for index, refURL := range options.ReferenceImageURLs {
		refURL = strings.TrimSpace(refURL)
		if refURL == "" {
			continue
		}
		mediaType := aliyunWanxReferenceMediaType(refURL, index, isR2V)
		reqBody.Input.Media = append(reqBody.Input.Media, aliyunWanxMedia{
			Type: mediaType,
			URL:  refURL,
		})
	}

	if options.Resolution != "" {
		reqBody.Parameters.Resolution = strings.ToUpper(options.Resolution)
	}
	if isR2V && options.AspectRatio != "" {
		reqBody.Parameters.Ratio = options.AspectRatio
	}
	if options.Duration > 0 {
		reqBody.Parameters.Duration = options.Duration
	}
	if options.Seed != 0 {
		reqBody.Parameters.Seed = &options.Seed
	}
	if options.Watermark != nil {
		reqBody.Parameters.Watermark = options.Watermark
	}
	if isR2V {
		promptExtend := false
		reqBody.Parameters.PromptExtend = &promptExtend
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	endpoint := c.BaseURL + c.Endpoint
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-DashScope-Async", "enable")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s [POST %s]", resp.StatusCode, string(body), endpoint)
	}

	var result aliyunWanxResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w, body: %s", err, string(body))
	}

	if result.Code != "" || result.Message != "" {
		return nil, fmt.Errorf("aliyun wanx error: %s %s", strings.TrimSpace(result.Code), strings.TrimSpace(result.Message))
	}
	if result.Output.Code != "" || result.Output.Message != "" {
		return nil, fmt.Errorf("aliyun wanx task error: %s %s", strings.TrimSpace(result.Output.Code), strings.TrimSpace(result.Output.Message))
	}

	return &VideoResult{
		TaskID:    result.Output.TaskID,
		Status:    result.Output.TaskStatus,
		VideoURL:  result.Output.VideoURL,
		Completed: strings.EqualFold(result.Output.TaskStatus, "SUCCEEDED"),
	}, nil
}

func (c *AliyunWanxClient) GetTaskStatus(taskID string) (*VideoResult, error) {
	endpoint := c.BaseURL + c.buildTaskStatusPath(taskID)
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var result aliyunWanxResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w, body: %s", err, string(body))
	}

	videoResult := &VideoResult{
		TaskID:    result.Output.TaskID,
		Status:    result.Output.TaskStatus,
		VideoURL:  result.Output.VideoURL,
		Completed: strings.EqualFold(result.Output.TaskStatus, "SUCCEEDED"),
	}
	if result.Output.Message != "" {
		videoResult.Error = result.Output.Message
	} else if result.Message != "" {
		videoResult.Error = result.Message
	}

	return videoResult, nil
}

func (c *AliyunWanxClient) GetLastUsage() usage.TokenUsage {
	return c.lastUsage
}
