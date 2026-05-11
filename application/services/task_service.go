package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/drama-generator/backend/domain/models"
	"github.com/drama-generator/backend/pkg/logger"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const maxStoredTaskResultBytes = 8 * 1024 * 1024

type TaskService struct {
	db  *gorm.DB
	log *logger.Logger
}

func NewTaskService(db *gorm.DB, log *logger.Logger) *TaskService {
	return &TaskService{
		db:  db,
		log: log,
	}
}

// CreateTask 创建新任务
func (s *TaskService) CreateTask(taskType, resourceID string) (*models.AsyncTask, error) {
	task := &models.AsyncTask{
		ID:         uuid.New().String(),
		Type:       taskType,
		Status:     "pending",
		Progress:   0,
		ResourceID: resourceID,
	}

	if err := s.db.Create(task).Error; err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	return task, nil
}

// CreateOrGetActiveTask returns an existing active task (pending/processing) for the same type+resource.
// The returned bool indicates whether a new task row was created.
func (s *TaskService) CreateOrGetActiveTask(taskType, resourceID string) (*models.AsyncTask, bool, error) {
	var existing models.AsyncTask
	err := s.db.
		Where("type = ? AND resource_id = ? AND status IN ?", taskType, resourceID, []string{"pending", "processing"}).
		Order("created_at DESC").
		First(&existing).Error
	if err == nil {
		return &existing, false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, fmt.Errorf("failed to query active task: %w", err)
	}

	task, createErr := s.CreateTask(taskType, resourceID)
	if createErr != nil {
		return nil, false, createErr
	}
	return task, true, nil
}

// UpdateTaskStatus 更新任务状态
func (s *TaskService) UpdateTaskStatus(taskID, status string, progress int, message string) error {
	updates := map[string]interface{}{
		"status":     status,
		"progress":   progress,
		"message":    message,
		"updated_at": time.Now(),
	}

	if status == "completed" || status == "failed" {
		now := time.Now()
		updates["completed_at"] = &now
	}

	return s.db.Model(&models.AsyncTask{}).
		Where("id = ?", taskID).
		Updates(updates).Error
}

// UpdateTaskError 更新任务错误
func (s *TaskService) UpdateTaskError(taskID string, err error) error {
	now := time.Now()
	return s.db.Model(&models.AsyncTask{}).
		Where("id = ?", taskID).
		Updates(map[string]interface{}{
			"status":       "failed",
			"error":        err.Error(),
			"progress":     0,
			"completed_at": &now,
			"updated_at":   time.Now(),
		}).Error
}

// UpdateTaskResult 更新任务结果
func (s *TaskService) UpdateTaskResult(taskID string, result interface{}) error {
	resultJSON, err := marshalTaskResult(result)
	if err != nil {
		return fmt.Errorf("failed to marshal result: %w", err)
	}

	now := time.Now()
	return s.db.Model(&models.AsyncTask{}).
		Where("id = ?", taskID).
		Updates(map[string]interface{}{
			"status":       "completed",
			"progress":     100,
			"result":       string(resultJSON),
			"completed_at": &now,
			"updated_at":   time.Now(),
		}).Error
}

// UpdateTaskProgressResult updates an in-flight task with progress and partial result payload.
func (s *TaskService) UpdateTaskProgressResult(taskID, status string, progress int, message string, result interface{}) error {
	resultJSON, err := marshalTaskResult(result)
	if err != nil {
		return fmt.Errorf("failed to marshal progress result: %w", err)
	}

	updates := map[string]interface{}{
		"status":     status,
		"progress":   progress,
		"message":    message,
		"result":     string(resultJSON),
		"updated_at": time.Now(),
	}

	if status == "completed" || status == "failed" {
		now := time.Now()
		updates["completed_at"] = &now
	}

	return s.db.Model(&models.AsyncTask{}).
		Where("id = ?", taskID).
		Updates(updates).Error
}

// GetTask 获取任务信息
func marshalTaskResult(result interface{}) ([]byte, error) {
	resultJSON, err := json.Marshal(result)
	if err != nil {
		return nil, err
	}
	if len(resultJSON) <= maxStoredTaskResultBytes {
		return resultJSON, nil
	}

	summary := map[string]interface{}{
		"result_omitted": true,
		"reason":         "task result exceeded storage size limit",
		"original_bytes": len(resultJSON),
	}
	resultValue := reflect.ValueOf(result)
	if resultValue.Kind() == reflect.Map && resultValue.Type().Key().Kind() == reflect.String {
		keyType := resultValue.Type().Key()
		for _, key := range []string{"total", "count", "episode_id", "drama_id", "total_duration", "duration_minutes", "segments_completed", "segment_total", "is_partial"} {
			mapValue := resultValue.MapIndex(reflect.ValueOf(key).Convert(keyType))
			if mapValue.IsValid() {
				summary[key] = mapValue.Interface()
			}
		}
	}
	return json.Marshal(summary)
}

func (s *TaskService) GetTask(taskID string) (*models.AsyncTask, error) {
	var task models.AsyncTask
	if err := s.db.Where("id = ?", taskID).First(&task).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// GetTasksByResource 获取资源相关的所有任务
func (s *TaskService) GetTasksByResource(resourceID string) ([]*models.AsyncTask, error) {
	var tasks []*models.AsyncTask
	if err := s.db.Where("resource_id = ?", resourceID).
		Order("created_at DESC").
		Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}
