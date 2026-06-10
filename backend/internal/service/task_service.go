package service

import (
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/nas-ordertable/backend/internal/model"
	"github.com/nas-ordertable/backend/internal/repository"
)

type TaskService struct{}

func NewTaskService() *TaskService {
	return &TaskService{}
}

func (s *TaskService) Create(userID, tableID string, req *model.CreateTaskRequest) (*model.Task, error) {
	// Check access
	hasAccess, perm, err := repository.UserHasAccessToTable(userID, tableID)
	if err != nil || !hasAccess {
		return nil, errors.New("access denied")
	}
	if perm == "read" {
		return nil, errors.New("read-only access")
	}

	// Get next sort order
	tasks, _ := repository.ListTasksByTable(tableID)
	nextOrder := 0
	if len(tasks) > 0 {
		nextOrder = tasks[len(tasks)-1].SortOrder + 1
	}

	now := model.NowMs()
	task := &model.Task{
		ID:          uuid.New().String(),
		TableID:     tableID,
		Title:       req.Title,
		Description: req.Description,
		IsCompleted: false,
		Priority:    req.Priority,
		SortOrder:   nextOrder,
		DueTime:     req.DueTime,
		AssignedTo:  req.AssignedTo,
		Version:     1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := repository.CreateTask(task); err != nil {
		return nil, err
	}

	s.writeSyncLog(userID, "task", task.ID, "create", task, 1)

	return task, nil
}

func (s *TaskService) GetByID(userID, taskID string) (*model.Task, error) {
	task, err := repository.GetTaskByID(taskID)
	if err != nil || task == nil {
		return nil, errors.New("task not found")
	}

	// Check access via table
	hasAccess, _, err := repository.UserHasAccessToTable(userID, task.TableID)
	if err != nil || !hasAccess {
		return nil, errors.New("access denied")
	}
	return task, nil
}

func (s *TaskService) Update(userID, taskID string, req *model.UpdateTaskRequest) (*model.Task, error) {
	task, err := repository.GetTaskByID(taskID)
	if err != nil || task == nil {
		return nil, errors.New("task not found")
	}

	hasAccess, perm, err := repository.UserHasAccessToTable(userID, task.TableID)
	if err != nil || !hasAccess {
		return nil, errors.New("access denied")
	}
	if perm == "read" {
		return nil, errors.New("read-only access")
	}

	// Apply changes
	if req.Title != "" {
		task.Title = req.Title
	}
	if req.Description != "" {
		task.Description = req.Description
	}
	if req.IsCompleted != nil {
		task.IsCompleted = *req.IsCompleted
		if *req.IsCompleted {
			now := model.NowMs()
			task.CompletedAt = &now
		} else {
			task.CompletedAt = nil
		}
	}
	if req.Priority != nil {
		task.Priority = *req.Priority
	}
	if req.DueTime != nil {
		task.DueTime = req.DueTime
	}
	if req.AssignedTo != nil {
		task.AssignedTo = req.AssignedTo
	}
	task.Version = req.Version
	task.UpdatedAt = model.NowMs()

	ok, err := repository.UpdateTask(task)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("version conflict")
	}

	// Reload
	updated, _ := repository.GetTaskByID(taskID)

	s.writeSyncLog(userID, "task", taskID, "update", updated, updated.Version)

	return updated, nil
}

func (s *TaskService) Delete(userID, taskID string) error {
	task, err := repository.GetTaskByID(taskID)
	if err != nil || task == nil {
		return errors.New("task not found")
	}

	hasAccess, perm, err := repository.UserHasAccessToTable(userID, task.TableID)
	if err != nil || !hasAccess {
		return errors.New("access denied")
	}
	if perm == "read" {
		return errors.New("read-only access")
	}

	s.writeSyncLog(userID, "task", taskID, "delete", task, task.Version)

	return repository.DeleteTask(taskID)
}

func (s *TaskService) Reorder(userID string, req *model.ReorderRequest) error {
	hasAccess, perm, err := repository.UserHasAccessToTable(userID, req.TableID)
	if err != nil || !hasAccess {
		return errors.New("access denied")
	}
	if perm == "read" {
		return errors.New("read-only access")
	}

	return repository.BatchReorderTasks(req.Tasks)
}

func (s *TaskService) writeSyncLog(userID, entityType, entityID, operation string, entity interface{}, version int) {
	payload := "{}"
	if entity != nil {
		if b, err := json.Marshal(entity); err == nil {
			payload = string(b)
		}
	}
	log := &model.SyncLog{
		UserID:     userID,
		EntityType: entityType,
		EntityID:   entityID,
		Operation:  operation,
		Payload:    payload,
		Version:    version,
		CreatedAt:  model.NowMs(),
	}
	repository.InsertSyncLog(log)
}
