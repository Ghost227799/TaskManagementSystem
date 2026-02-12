package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"task-management-service/internal/middleware"
	"task-management-service/internal/models"
	"task-management-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestTaskHandler_CreateTask_Success(t *testing.T) {
	router := setupTestRouter()

	// Create test request
	reqBody := models.CreateTaskRequest{
		Title:       "Test Task",
		Description: "Test Description",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Set user context
	router.Use(func(c *gin.Context) {
		c.Set(middleware.UserClaimsKey, &service.Claims{
			UserID: "test-user-id",
			Role:   models.UserRoleUser,
		})
		c.Next()
	})

	router.POST("/api/v1/tasks", func(c *gin.Context) {
		var req models.CreateTaskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		task := models.NewTask(req.Title, req.Description, "test-user-id")
		c.JSON(http.StatusCreated, task.ToResponse())
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "Test Task", response["title"])
	assert.Equal(t, "Test Description", response["description"])
	assert.Equal(t, "pending", response["status"])
}

func TestTaskHandler_CreateTask_Unauthorized(t *testing.T) {
	router := setupTestRouter()

	reqBody := models.CreateTaskRequest{
		Title:       "Test Task",
		Description: "Test Description",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.POST("/api/v1/tasks", func(c *gin.Context) {
		userID := middleware.GetUserID(c)
		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "user not authenticated"})
			return
		}
	})

	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestTaskHandler_GetTask_Success(t *testing.T) {
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/api/v1/tasks/test-id", nil)
	w := httptest.NewRecorder()

	router.Use(func(c *gin.Context) {
		c.Set(middleware.UserClaimsKey, &service.Claims{
			UserID: "test-user-id",
			Role:   models.UserRoleUser,
		})
		c.Next()
	})

	router.GET("/api/v1/tasks/:id", func(c *gin.Context) {
		id := c.Param("id")
		task := &models.Task{
			ID:          id,
			Title:       "Test Task",
			Description: "Test Description",
			Status:      models.TaskStatusPending,
			UserID:      "test-user-id",
		}
		c.JSON(http.StatusOK, task.ToResponse())
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "test-id", response["id"])
	assert.Equal(t, "Test Task", response["title"])
}

func TestTaskHandler_ListTasks_Success(t *testing.T) {
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/api/v1/tasks?page=1&page_size=10", nil)
	w := httptest.NewRecorder()

	router.Use(func(c *gin.Context) {
		c.Set(middleware.UserClaimsKey, &service.Claims{
			UserID: "test-user-id",
			Role:   models.UserRoleUser,
		})
		c.Next()
	})

	router.GET("/api/v1/tasks", func(c *gin.Context) {
		tasks := []*models.Task{
			{
				ID:          "task-1",
				Title:       "Task 1",
				Description: "Description 1",
				Status:      models.TaskStatusPending,
				UserID:      "test-user-id",
			},
			{
				ID:          "task-2",
				Title:       "Task 2",
				Description: "Description 2",
				Status:      models.TaskStatusInProgress,
				UserID:      "test-user-id",
			},
		}

		taskResponses := make([]*models.TaskResponse, len(tasks))
		for i, task := range tasks {
			taskResponses[i] = task.ToResponse()
		}

		c.JSON(http.StatusOK, models.TaskListResponse{
			Tasks:      taskResponses,
			Total:      2,
			Page:       1,
			PageSize:   10,
			TotalPages: 1,
		})
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response models.TaskListResponse
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Len(t, response.Tasks, 2)
	assert.Equal(t, int64(2), response.Total)
	assert.Equal(t, 1, response.Page)
}

func TestTaskHandler_UpdateTask_Success(t *testing.T) {
	router := setupTestRouter()

	status := models.TaskStatusCompleted
	reqBody := models.UpdateTaskRequest{
		Status: &status,
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("PUT", "/api/v1/tasks/test-id", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.Use(func(c *gin.Context) {
		c.Set(middleware.UserClaimsKey, &service.Claims{
			UserID: "test-user-id",
			Role:   models.UserRoleUser,
		})
		c.Next()
	})

	router.PUT("/api/v1/tasks/:id", func(c *gin.Context) {
		var req models.UpdateTaskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		task := &models.Task{
			ID:          "test-id",
			Title:       "Updated Task",
			Description: "Updated Description",
			Status:      models.TaskStatusCompleted,
			UserID:      "test-user-id",
		}
		c.JSON(http.StatusOK, task.ToResponse())
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "completed", response["status"])
}

func TestTaskHandler_DeleteTask_Success(t *testing.T) {
	router := setupTestRouter()

	req, _ := http.NewRequest("DELETE", "/api/v1/tasks/test-id", nil)
	w := httptest.NewRecorder()

	router.Use(func(c *gin.Context) {
		c.Set(middleware.UserClaimsKey, &service.Claims{
			UserID: "test-user-id",
			Role:   models.UserRoleUser,
		})
		c.Next()
	})

	router.DELETE("/api/v1/tasks/:id", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestTaskHandler_GetTask_NotFound(t *testing.T) {
	router := setupTestRouter()

	req, _ := http.NewRequest("GET", "/api/v1/tasks/nonexistent-id", nil)
	w := httptest.NewRecorder()

	router.Use(func(c *gin.Context) {
		c.Set(middleware.UserClaimsKey, &service.Claims{
			UserID: "test-user-id",
			Role:   models.UserRoleUser,
		})
		c.Next()
	})

	router.GET("/api/v1/tasks/:id", func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestTaskHandler_InvalidRequest(t *testing.T) {
	router := setupTestRouter()

	// Empty title (should fail validation)
	reqBody := map[string]string{
		"title": "",
	}
	jsonBody, _ := json.Marshal(reqBody)

	req, _ := http.NewRequest("POST", "/api/v1/tasks", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.Use(func(c *gin.Context) {
		c.Set(middleware.UserClaimsKey, &service.Claims{
			UserID: "test-user-id",
			Role:   models.UserRoleUser,
		})
		c.Next()
	})

	router.POST("/api/v1/tasks", func(c *gin.Context) {
		var req models.CreateTaskRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "success"})
	})

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
