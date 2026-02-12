package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"task-management-service/internal/config"
	"task-management-service/internal/models"
	"task-management-service/internal/repository"
	"task-management-service/pkg/database"
)

// TaskAutoCompleteWorker handles automatic task completion
type TaskAutoCompleteWorker struct {
	taskRepo          repository.TaskRepository
	autoCompleteDelay time.Duration
	taskChan          chan string
	wg                sync.WaitGroup
	quit              chan struct{}
}

// NewTaskAutoCompleteWorker creates a new worker
func NewTaskAutoCompleteWorker(taskRepo repository.TaskRepository, autoCompleteDelay time.Duration, queueSize int) *TaskAutoCompleteWorker {
	return &TaskAutoCompleteWorker{
		taskRepo:          taskRepo,
		autoCompleteDelay: autoCompleteDelay,
		taskChan:          make(chan string, queueSize),
		quit:              make(chan struct{}),
	}
}

// Start starts the worker
func (w *TaskAutoCompleteWorker) Start(ctx context.Context, numWorkers int) {
	log.Printf("Starting %d auto-complete workers", numWorkers)

	// Start worker goroutines
	for i := 0; i < numWorkers; i++ {
		w.wg.Add(1)
		go w.worker(ctx, i)
	}

	// Start the task scheduler
	w.wg.Add(1)
	go w.scheduler(ctx)

	log.Println("Auto-complete worker started")
}

// Stop stops the worker gracefully
func (w *TaskAutoCompleteWorker) Stop() {
	close(w.quit)
	w.wg.Wait()
	close(w.taskChan)
	log.Println("Auto-complete worker stopped")
}

// ScheduleTask schedules a task for auto-completion
func (w *TaskAutoCompleteWorker) ScheduleTask(taskID string) {
	select {
	case w.taskChan <- taskID:
		log.Printf("Scheduled task %s for auto-completion", taskID)
	default:
		log.Printf("Task queue full, skipping task %s", taskID)
	}
}

// worker processes tasks from the queue
func (w *TaskAutoCompleteWorker) worker(ctx context.Context, id int) {
	defer w.wg.Done()
	log.Printf("Worker %d started", id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker %d stopping due to context cancellation", id)
			return
		case <-w.quit:
			log.Printf("Worker %d stopping", id)
			return
		case taskID, ok := <-w.taskChan:
			if !ok {
				return
			}
			w.processTask(ctx, taskID)
		}
	}
}

// scheduler periodically checks for tasks to auto-complete
func (w *TaskAutoCompleteWorker) scheduler(ctx context.Context) {
	defer w.wg.Done()
	log.Println("Task scheduler started")

	ticker := time.NewTicker(w.autoCompleteDelay)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("Scheduler stopping due to context cancellation")
			return
		case <-w.quit:
			log.Println("Scheduler stopping")
			return
		case <-ticker.C:
			w.scanAndScheduleTasks(ctx)
		}
	}
}

// scanAndScheduleTasks scans for pending/in-progress tasks and schedules them
func (w *TaskAutoCompleteWorker) scanAndScheduleTasks(ctx context.Context) {
	tasks, err := w.taskRepo.GetPendingTasks(ctx)
	if err != nil {
		log.Printf("Error fetching pending tasks: %v", err)
		return
	}

	for _, task := range tasks {
		select {
		case <-ctx.Done():
			return
		case <-w.quit:
			return
		default:
			w.ScheduleTask(task.ID)
		}
	}
}

// processTask marks a task as completed if it's still pending/in-progress
func (w *TaskAutoCompleteWorker) processTask(ctx context.Context, taskID string) {
	// Check if task still exists and is not completed
	task, err := w.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		log.Printf("Task %s not found or error: %v", taskID, err)
		return
	}

	// Only complete if still pending or in_progress
	if task.Status == models.TaskStatusCompleted {
		log.Printf("Task %s already completed, skipping", taskID)
		return
	}

	// Mark as completed
	task.Status = models.TaskStatusCompleted
	task.UpdatedAt = time.Now()

	if err := w.taskRepo.Update(ctx, task); err != nil {
		log.Printf("Failed to auto-complete task %s: %v", taskID, err)
		return
	}

	log.Printf("Task %s auto-completed successfully", taskID)
}

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := database.NewPostgreSQL(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repository
	taskRepo := repository.NewTaskRepository(db.DB)

	// Create worker
	worker := NewTaskAutoCompleteWorker(taskRepo, cfg.Worker.AutoCompleteDelay, cfg.Worker.QueueSize)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start worker
	worker.Start(ctx, cfg.Worker.WorkersCount)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down worker...")
	cancel()
	worker.Stop()
}
