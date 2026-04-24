package video

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto" // Added for explicit MIME header control
	"path/filepath"
	"strings"
	"time"

	"github.com/drama-generator/backend/pkg/httpclient"
	"github.com/drama-generator/backend/pkg/usage"
)

type OpenAISoraClient struct {
	BaseURL    string
	APIKey     string
	Model      string
	Endpoint   string
	QueryEndpoint string
	HTTPClient *http.Client
	lastUsage  usage.TokenUsage
}

type OpenAISoraResponse struct {
	ID          string `json:"id"`
	TaskID      string `json:"task_id,omitempty"`
	Object      string `json:"object"`
	Model       string `json:"model"`
	Status      string `json:"status"`
	Progress    int    `json:"progress"`
	CreatedAt   int64  `json:"created_at"`
	CompletedAt int64  `json:"completed_at"`
	Size        string `json:"size"`
	Seconds     string `json:"seconds"`
	Quality     string `json:"quality"`
	VideoURL    string `json:"video_url"` // 直接的video_url字段
	Video       struct {
		URL string `json:"url"`
	} `json:"video"` // 嵌套的video.url字段（兼容）
	Metadata struct {
		URL string `json:"url"`
	} `json:"metadata"`
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

type openAIVideoGenerationRequest struct {
	Model    string                         `json:"model"`
	Prompt   string                         `json:"prompt"`
	Metadata openAIVideoGenerationMetadata  `json:"metadata,omitempty"`
}

type openAIVideoGenerationMetadata struct {
	Ratio      string                             `json:"ratio,omitempty"`
	Duration   int                                `json:"duration,omitempty"`
	Resolution string                             `json:"resolution,omitempty"`
	GenerateAudio *bool                           `json:"generate_audio,omitempty"`
	Watermark     *bool                           `json:"watermark,omitempty"`
	Content    []openAIVideoGenerationContentItem `json:"content,omitempty"`
}

type openAIVideoGenerationContentItem struct {
	Type     string                  `json:"type"`
	Text     string                  `json:"text,omitempty"`
	ImageURL *openAIVideoMediaObject `json:"image_url,omitempty"`
	Role     string                  `json:"role,omitempty"`
}

type openAIVideoMediaObject struct {
	URL string `json:"url"`
}

type openAIErrorPayload struct {
	Message string `json:"message"`
	Code    string `json:"code"`
	Type    string `json:"type"`
}

func NewOpenAISoraClient(baseURL, apiKey, model, endpoint, queryEndpoint string) *OpenAISoraClient {
	if endpoint == "" {
		endpoint = "/videos"
	}
	if queryEndpoint == "" {
		queryEndpoint = "/videos/{taskId}"
	}
	return &OpenAISoraClient{
		BaseURL:       baseURL,
		APIKey:        apiKey,
		Model:         model,
		Endpoint:      endpoint,
		QueryEndpoint: queryEndpoint,
		HTTPClient: &http.Client{
			Timeout: 300 * time.Second,
		},
	}
}

func (c *OpenAISoraClient) shouldUseJSONVideoGeneration(model string) bool {
	normalizedEndpoint := strings.ToLower(strings.TrimSpace(c.Endpoint))
	normalizedModel := strings.ToLower(strings.TrimSpace(model))
	return strings.Contains(normalizedEndpoint, "/video/generations") || strings.HasPrefix(normalizedModel, "ant-")
}

func (c *OpenAISoraClient) buildTaskStatusPath(taskID string) string {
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

func getOpenAICompatibleErrorMessage(errObj openAIErrorPayload, fallback string) string {
	if errObj.Message != "" {
		return errObj.Message
	}
	return strings.TrimSpace(fallback)
}

func (c *OpenAISoraClient) GenerateVideo(imageURL, prompt string, opts ...VideoOption) (*VideoResult, error) {
	c.lastUsage = usage.TokenUsage{}
	options := &VideoOptions{
		Duration: 4,
	}

	for _, opt := range opts {
		opt(options)
	}

	model := c.Model
	if options.Model != "" {
		model = options.Model
	}

	endpoint := c.BaseURL + c.Endpoint

	var req *http.Request
	var err error
	if c.shouldUseJSONVideoGeneration(model) {
		requestBody := openAIVideoGenerationRequest{
			Model:  model,
			Prompt: prompt,
			Metadata: openAIVideoGenerationMetadata{
				Ratio:         options.AspectRatio,
				Duration:      options.Duration,
				Resolution:    options.Resolution,
				GenerateAudio: options.GenerateAudio,
				Watermark:     options.Watermark,
			},
		}
		requestBody.Metadata.Content = append(requestBody.Metadata.Content, openAIVideoGenerationContentItem{
			Type: "text",
			Text: prompt,
		})
		if imageURL != "" {
			requestBody.Metadata.Content = append(requestBody.Metadata.Content, openAIVideoGenerationContentItem{
				Type:     "image_url",
				ImageURL: &openAIVideoMediaObject{URL: imageURL},
				Role:     "first_frame",
			})
		}
		for _, refURL := range options.ReferenceImageURLs {
			requestBody.Metadata.Content = append(requestBody.Metadata.Content, openAIVideoGenerationContentItem{
				Type:     "image_url",
				ImageURL: &openAIVideoMediaObject{URL: refURL},
				Role:     "reference_image",
			})
		}
		if options.FirstFrameURL != "" && imageURL == "" {
			requestBody.Metadata.Content = append(requestBody.Metadata.Content, openAIVideoGenerationContentItem{
				Type:     "image_url",
				ImageURL: &openAIVideoMediaObject{URL: options.FirstFrameURL},
				Role:     "first_frame",
			})
		}
		if options.LastFrameURL != "" {
			requestBody.Metadata.Content = append(requestBody.Metadata.Content, openAIVideoGenerationContentItem{
				Type:     "image_url",
				ImageURL: &openAIVideoMediaObject{URL: options.LastFrameURL},
				Role:     "last_frame",
			})
		}

		jsonBody, marshalErr := json.Marshal(requestBody)
		if marshalErr != nil {
			return nil, fmt.Errorf("marshal request: %w", marshalErr)
		}
		req, err = http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonBody))
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
	} else {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)

		writer.WriteField("model", model)
		writer.WriteField("prompt", prompt)

		if options.Duration > 0 {
			writer.WriteField("seconds", fmt.Sprintf("%d", options.Duration))
		}

		if options.Resolution != "" {
			writer.WriteField("size", options.Resolution)
		}

		if imageURL != "" {
			var imageData []byte
			var mimeType string
			filename := "reference_image.png"

			if strings.HasPrefix(imageURL, "data:") {
				parts := strings.Split(imageURL, ",")
				if len(parts) != 2 {
					return nil, fmt.Errorf("invalid data URI format")
				}

				header := parts[0]
				if strings.Contains(header, "image/jpeg") || strings.Contains(header, "image/jpg") {
					mimeType = "image/jpeg"
					filename = "reference.jpg"
				} else if strings.Contains(header, "image/png") {
					mimeType = "image/png"
					filename = "reference.png"
				} else if strings.Contains(header, "image/webp") {
					mimeType = "image/webp"
					filename = "reference.webp"
				} else {
					mimeType = "image/png"
				}

				decoded, decodeErr := base64.StdEncoding.DecodeString(parts[1])
				if decodeErr != nil {
					return nil, fmt.Errorf("failed to decode base64 image: %w", decodeErr)
				}
				imageData = decoded
			} else {
				resp, downloadErr := httpclient.Default().Get(imageURL)
				if downloadErr != nil {
					return nil, fmt.Errorf("failed to download reference image: %w", downloadErr)
				}
				defer resp.Body.Close()

				if resp.StatusCode != http.StatusOK {
					return nil, fmt.Errorf("failed to download reference image, status: %d", resp.StatusCode)
				}

				data, readErr := io.ReadAll(resp.Body)
				if readErr != nil {
					return nil, fmt.Errorf("failed to read downloaded image: %w", readErr)
				}
				imageData = data

				mimeType = resp.Header.Get("Content-Type")
				if mimeType == "" || mimeType == "application/octet-stream" {
					ext := filepath.Ext(imageURL)
					switch strings.ToLower(ext) {
					case ".jpg", ".jpeg":
						mimeType = "image/jpeg"
					case ".png":
						mimeType = "image/png"
					case ".webp":
						mimeType = "image/webp"
					default:
						mimeType = "image/png"
					}
				}

				base := filepath.Base(imageURL)
				if base != "" && base != "." {
					if idx := strings.Index(base, "?"); idx != -1 {
						base = base[:idx]
					}
					filename = base
				}
			}

			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="input_reference"; filename="%s"`, filename))
			h.Set("Content-Type", mimeType)

			part, createErr := writer.CreatePart(h)
			if createErr != nil {
				return nil, fmt.Errorf("create part: %w", createErr)
			}
			if _, writeErr := part.Write(imageData); writeErr != nil {
				return nil, fmt.Errorf("write image data: %w", writeErr)
			}
		}

		if closeErr := writer.Close(); closeErr != nil {
			return nil, fmt.Errorf("close multipart writer: %w", closeErr)
		}

		req, err = http.NewRequest("POST", endpoint, body)
		if err != nil {
			return nil, fmt.Errorf("create request: %w", err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
	}

	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var result OpenAISoraResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if result.Error.Message != "" {
		return nil, fmt.Errorf("openai error: %s", result.Error.Message)
	}

	taskID := result.ID
	if taskID == "" {
		taskID = result.TaskID
	}
	videoResult := &VideoResult{
		TaskID:    taskID,
		Status:    result.Status,
		Completed: result.Status == "completed" || result.Status == "succeeded",
	}

	// 优先使用video_url字段，兼容video.url和metadata.url结构
	if result.VideoURL != "" {
		videoResult.VideoURL = result.VideoURL
	} else if result.Video.URL != "" {
		videoResult.VideoURL = result.Video.URL
	} else if result.Metadata.URL != "" {
		videoResult.VideoURL = result.Metadata.URL
	}

	return videoResult, nil
}

func (c *OpenAISoraClient) GetTaskStatus(taskID string) (*VideoResult, error) {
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

	var result OpenAISoraResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	responseTaskID := result.ID
	if responseTaskID == "" {
		responseTaskID = result.TaskID
	}
	videoResult := &VideoResult{
		TaskID:    responseTaskID,
		Status:    result.Status,
		Completed: result.Status == "completed" || result.Status == "succeeded",
	}

	if result.Error.Message != "" {
		videoResult.Error = result.Error.Message
	}

	// 优先使用video_url字段，兼容video.url和metadata.url结构
	if result.VideoURL != "" {
		videoResult.VideoURL = result.VideoURL
	} else if result.Video.URL != "" {
		videoResult.VideoURL = result.Video.URL
	} else if result.Metadata.URL != "" {
		videoResult.VideoURL = result.Metadata.URL
	}

	if videoResult.Error == "" && videoResult.Completed && videoResult.VideoURL == "" {
		var fallback struct {
			Error openAIErrorPayload `json:"error"`
		}
		if err := json.Unmarshal(body, &fallback); err == nil {
			videoResult.Error = getOpenAICompatibleErrorMessage(fallback.Error, videoResult.Error)
		}
	}

	return videoResult, nil
}

func (c *OpenAISoraClient) GetLastUsage() usage.TokenUsage {
	return c.lastUsage
}
