package video

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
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
	Type           string `json:"type"`
	URL            string `json:"url"`
	ReferenceVoice string `json:"reference_voice,omitempty"`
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

type aliyunWanxUploadPolicy struct {
	Data struct {
		UploadHost          string `json:"upload_host"`
		UploadDir           string `json:"upload_dir"`
		Policy              string `json:"policy"`
		Signature           string `json:"signature"`
		OSSAccessKeyID      string `json:"oss_access_key_id"`
		XOSSObjectACL       string `json:"x_oss_object_acl"`
		XOSSForbidOverwrite string `json:"x_oss_forbid_overwrite"`
		Expire              int64  `json:"expire"`
	} `json:"data"`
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

func isLocalFileURL(value string) bool {
	return strings.HasPrefix(strings.TrimSpace(value), "file://")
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
	needsOSSResolve := false

	isR2V := isAliyunWanxR2VModel(model)
	usedMediaTypes := map[string]struct{}{}
	appendMedia := func(mediaType, url string, referenceVoice string) {
		if mediaType == "" || strings.TrimSpace(url) == "" {
			return
		}
		// Wan i2v accepts only one media item per role, such as first_frame and last_frame.
		// R2V intentionally allows repeated reference_image/reference_video items.
		if !isR2V {
			if _, exists := usedMediaTypes[mediaType]; exists {
				return
			}
			usedMediaTypes[mediaType] = struct{}{}
		}
		reqBody.Input.Media = append(reqBody.Input.Media, aliyunWanxMedia{
			Type:           mediaType,
			URL:            url,
			ReferenceVoice: strings.TrimSpace(referenceVoice),
		})
	}
	if imageURL != "" {
		preparedURL, uploaded, err := c.prepareMediaURL(imageURL)
		if err != nil {
			return nil, err
		}
		if uploaded {
			needsOSSResolve = true
		}
		appendMedia(aliyunWanxReferenceMediaType(preparedURL, 0, isR2V), preparedURL, "")
	}
	if options.FirstFrameURL != "" {
		appendMedia("first_frame", options.FirstFrameURL, "")
	}
	if options.LastFrameURL != "" {
		appendMedia("last_frame", options.LastFrameURL, "")
	}
	preparedVoiceURLs := make([]string, 0, len(options.ReferenceVoiceURLs))
	for _, voiceURL := range options.ReferenceVoiceURLs {
		voiceURL = strings.TrimSpace(voiceURL)
		if voiceURL == "" {
			continue
		}
		preparedURL, uploaded, err := c.prepareMediaURL(voiceURL)
		if err != nil {
			return nil, err
		}
		if uploaded {
			needsOSSResolve = true
		}
		preparedVoiceURLs = append(preparedVoiceURLs, preparedURL)
	}
	for index, refURL := range options.ReferenceImageURLs {
		refURL = strings.TrimSpace(refURL)
		if refURL == "" {
			continue
		}
		preparedURL, uploaded, err := c.prepareMediaURL(refURL)
		if err != nil {
			return nil, err
		}
		if uploaded {
			needsOSSResolve = true
		}
		mediaType := aliyunWanxReferenceMediaType(preparedURL, index, isR2V)
		referenceVoice := ""
		if isR2V && index < len(preparedVoiceURLs) {
			referenceVoice = preparedVoiceURLs[index]
		}
		appendMedia(mediaType, preparedURL, referenceVoice)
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
	if needsOSSResolve {
		req.Header.Set("X-DashScope-OssResourceResolve", "enable")
	}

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

func (c *AliyunWanxClient) prepareMediaURL(rawURL string) (string, bool, error) {
	if !isLocalFileURL(rawURL) {
		return rawURL, false, nil
	}
	localPath := strings.TrimPrefix(strings.TrimSpace(rawURL), "file://")
	ossURL, err := c.uploadLocalFile(localPath)
	if err != nil {
		return "", false, err
	}
	return ossURL, true, nil
}

func (c *AliyunWanxClient) uploadLocalFile(localPath string) (string, error) {
	policyURL := c.BaseURL + "/uploads?action=getPolicy&model=" + c.Model
	req, err := http.NewRequest("GET", policyURL, nil)
	if err != nil {
		return "", fmt.Errorf("create upload policy request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("get upload policy: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read upload policy: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get upload policy failed (status %d): %s", resp.StatusCode, string(body))
	}

	var policy aliyunWanxUploadPolicy
	if err := json.Unmarshal(body, &policy); err != nil {
		return "", fmt.Errorf("parse upload policy: %w, body: %s", err, string(body))
	}
	if policy.Data.UploadHost == "" || policy.Data.UploadDir == "" {
		return "", fmt.Errorf("invalid upload policy response")
	}

	file, err := os.Open(localPath)
	if err != nil {
		return "", fmt.Errorf("open local media for upload: %w", err)
	}
	defer file.Close()

	key := strings.TrimRight(policy.Data.UploadDir, "/") + "/" + filepath.Base(localPath)
	var bodyBuf bytes.Buffer
	writer := multipart.NewWriter(&bodyBuf)
	fields := map[string]string{
		"OSSAccessKeyId": policy.Data.OSSAccessKeyID,
		"policy":         policy.Data.Policy,
		"Signature":      policy.Data.Signature,
		"key":            key,
	}
	if policy.Data.XOSSObjectACL != "" {
		fields["x-oss-object-acl"] = policy.Data.XOSSObjectACL
	}
	if policy.Data.XOSSForbidOverwrite != "" {
		fields["x-oss-forbid-overwrite"] = policy.Data.XOSSForbidOverwrite
	}
	for name, value := range fields {
		if value == "" {
			continue
		}
		if err := writer.WriteField(name, value); err != nil {
			return "", fmt.Errorf("write upload field: %w", err)
		}
	}
	part, err := writer.CreateFormFile("file", filepath.Base(localPath))
	if err != nil {
		return "", fmt.Errorf("create upload file field: %w", err)
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", fmt.Errorf("copy upload file: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("close upload body: %w", err)
	}

	uploadReq, err := http.NewRequest("POST", policy.Data.UploadHost, &bodyBuf)
	if err != nil {
		return "", fmt.Errorf("create upload request: %w", err)
	}
	uploadReq.Header.Set("Content-Type", writer.FormDataContentType())

	uploadResp, err := c.HTTPClient.Do(uploadReq)
	if err != nil {
		return "", fmt.Errorf("upload local media: %w", err)
	}
	defer uploadResp.Body.Close()
	uploadBody, _ := io.ReadAll(uploadResp.Body)
	if uploadResp.StatusCode < http.StatusOK || uploadResp.StatusCode >= http.StatusMultipleChoices {
		return "", fmt.Errorf("upload local media failed (status %d): %s", uploadResp.StatusCode, string(uploadBody))
	}

	return "oss://" + key, nil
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
