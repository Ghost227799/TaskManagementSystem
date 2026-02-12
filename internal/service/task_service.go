package service

import (
	"context"
	"errors"
	"time"

	"task-management-service/internal/models"
	"task-management-service/internal/repository"
)

var (
	// ErrTaskNotFound is returned when a task is not found
	ErrTaskNotFound = errors.New("task not found")
	// ErrUnauthorizedAccess is returned when a user tries to access another user's task
	ErrUnauthorizedAccess = errors.New("unauthorized access to task")
	// ErrInvalidTaskStatus is returned when an invalid task status is provided
	ErrInvalidTaskStatus = errors.New("invalid task status")
)

// TaskService defines the interface for task business operations
type TaskService interface {
	CreateTask(ctx context.Context, title, description, userID string) (*models.Task, error)
	GetTaskByID(ctx context.Context, id, userID string, isAdmin bool) (*models.Task, error)
	ListTasks(ctx context.Context, userID string, isAdmin bool, page, pageSize int) ([]*models.Task, int64, error)
	UpdateTask(ctx context.Context, id string, req *models.UpdateTaskRequest, userID string, isAdmin bool) (*models.Task, error)
	DeleteTask(ctx context.Context, id, userID string, isAdmin bool) error
	MarkTaskForAutoComplete(ctx context.Context, taskID string) error
	AutoCompleteTask(ctx context.Context, taskID string) error
}

// taskService implements TaskService
type taskService struct {
	repo              repository.TaskRepository
	autoCompleteDelay time.Duration
}

// NewTaskService creates a new TaskService
func NewTaskService(repo repository.TaskRepository, autoCompleteDelay time.Duration) TaskService {
	return &taskService{
		repo:              repo,
		autoCompleteDelay: autoCompleteDelay,
	}
}

// CreateTask creates a new task
func (s *taskService) CreateTask(ctx context.Context, title, description, userID string) (*models.Task, error) {
	task := models.NewTask(title, description, userID)
	if err := s.repo.Create(ctx, task); err != nil {
		return nil, err
	}
	return task, nil
}

// GetTaskByID retrieves a task by ID
func (s *taskService) GetTaskByID(ctx context.Context, id, userID string, isAdmin bool) (*models.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	// Check authorization
	if !isAdmin && task.UserID != userID {
		return nil, ErrUnauthorizedAccess
	}

	return task, nil
}

// ListTasks retrieves all tasks for a user
func (s *taskService) ListTasks(ctx context.Context, userID string, isAdmin bool, page, pageSize int) ([]*models.Task, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	return s.repo.GetByUserID(ctx, userID, page, pageSize)
}

// UpdateTask updates an existing task
func (s *taskService) UpdateTask(ctx context.Context, id string, req *models.UpdateTaskRequest, userID string, isAdmin bool) (*models.Task, error) {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return nil, ErrTaskNotFound
		}
		return nil, err
	}

	// Check authorization
	if !isAdmin && task.UserID != userID {
		return nil, ErrUnauthorizedAccess
	}

	// Update fields
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		if !isValidTaskStatus(*req.Status) {
			return nil, ErrInvalidTaskStatus
		}
		task.Status = *req.Status
	}

	task.UpdatedAt = time.Now()

	if err := s.repo.Update(ctx, task); err != nil {
		return nil, err
	}

	return task, nil
}

// DeleteTask deletes a task
func (s *taskService) DeleteTask(ctx context.Context, id, userID string, isAdmin bool) error {
	task, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return ErrTaskNotFound
		}
		return err
	}

	// Check authorization
	if !isAdmin && task.UserID != userID {
		return ErrUnauthorizedAccess
	}

	if isAdmin {
		return s.repo.Delete(ctx, id)
	}
	return s.repo.DeleteByUserID(ctx, id, userID)
}

// MarkTaskForAutoComplete marks a task for auto-completion (placeholder for worker integration)
func (s *taskService) MarkTaskForAutoComplete(ctx context.Context, taskID string) error {
	// This would typically send the task ID to a channel for background processing
	return nil
}

// AutoCompleteTask marks a task as completed
func (s *taskService) AutoCompleteTask(ctx context.Context, taskID string) error {
	task, err := s.repo.GetByID(ctx, taskID)
	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) {
			return ErrTaskNotFound
		}
		return err
	}

	// Only auto-complete if still pending or in_progress
	if task.Status == models.TaskStatusCompleted {
		return nil // Already completed
	}

	task.Status = models.TaskStatusCompleted
	task.UpdatedAt = time.Now()

	return s.repo.Update(ctx, task)
}

// GetAutoCompleteDelay returns the auto-complete delay duration
func (s *taskService) GetAutoCompleteDelay() time.Duration {
	return s.autoCompleteDelay
}

// isValidTaskStatus checks if a task status is valid
func isValidTaskStatus(status models.TaskStatus) bool {
	switch status {
	case models.TaskStatusPending, models.TaskStatusInProgress, models.TaskStatusCompleted:
		return true
	default:
		return false
	}
}
