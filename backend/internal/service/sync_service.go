package service

import (
	"encoding/json"
	"errors"

	"github.com/nas-ordertable/backend/internal/model"
	"github.com/nas-ordertable/backend/internal/repository"
)

type SyncService struct{}

func NewSyncService() *SyncService {
	return &SyncService{}
}

func (s *SyncService) Push(userID string, req *model.SyncPushRequest) (*model.SyncPushResponse, error) {
	results := make([]*model.SyncPushResult, 0, len(req.Operations))

	for _, op := range req.Operations {
		result := s.applyOperation(userID, op)
		results = append(results, result)
	}

	return &model.SyncPushResponse{Results: results}, nil
}

func (s *SyncService) applyOperation(userID string, op *model.SyncOperation) *model.SyncPushResult {
	switch op.EntityType {
	case "table":
		return s.applyTableOp(userID, op)
	case "task":
		return s.applyTaskOp(userID, op)
	case "table_share":
		return s.applyShareOp(userID, op)
	default:
		return &model.SyncPushResult{
			EntityID: op.EntityID,
			Status:   "rejected",
			Message:  "unknown entity type",
		}
	}
}

func (s *SyncService) applyTableOp(userID string, op *model.SyncOperation) *model.SyncPushResult {
	switch op.Operation {
	case "create":
		var table model.Table
		if err := json.Unmarshal([]byte(op.Payload), &table); err != nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "invalid payload"}
		}
		// Ensure owner is the current user
		table.OwnerID = userID
		if err := repository.CreateTable(&table); err != nil {
			// If already exists, skip
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied", ServerVersion: table.Version}
		}
		// Write sync log
		s.writeSyncLog(userID, "table", table.ID, "create", &table, table.Version)
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied", ServerVersion: table.Version}

	case "update":
		var table model.Table
		if err := json.Unmarshal([]byte(op.Payload), &table); err != nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "invalid payload"}
		}
		// Check access
		hasAccess, perm, _ := repository.UserHasAccessToTable(userID, op.EntityID)
		if !hasAccess || perm == "read" {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "access denied"}
		}
		// Direct update for sync (uses the version from client)
		table.UpdatedAt = model.NowMs()
		if err := repository.UpdateTableDirect(&table); err != nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "conflict", Message: err.Error()}
		}
		s.writeSyncLog(userID, "table", table.ID, "update", &table, table.Version)
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied", ServerVersion: table.Version}

	case "delete":
		table, err := repository.GetTableByID(op.EntityID)
		if err != nil || table == nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied"}
		}
		if table.OwnerID != userID {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "only owner can delete"}
		}
		repository.DeleteTable(op.EntityID)
		s.writeSyncLog(userID, "table", op.EntityID, "delete", table, table.Version)
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied"}

	default:
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "unknown operation"}
	}
}

func (s *SyncService) applyTaskOp(userID string, op *model.SyncOperation) *model.SyncPushResult {
	switch op.Operation {
	case "create":
		var task model.Task
		if err := json.Unmarshal([]byte(op.Payload), &task); err != nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "invalid payload"}
		}
		hasAccess, perm, _ := repository.UserHasAccessToTable(userID, task.TableID)
		if !hasAccess || perm == "read" {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "access denied"}
		}
		if err := repository.CreateTask(&task); err != nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied", ServerVersion: task.Version}
		}
		s.writeSyncLog(userID, "task", task.ID, "create", &task, task.Version)
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied", ServerVersion: task.Version}

	case "update":
		var task model.Task
		if err := json.Unmarshal([]byte(op.Payload), &task); err != nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "invalid payload"}
		}
		existing, _ := repository.GetTaskByID(task.ID)
		if existing == nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "task not found"}
		}
		hasAccess, perm, _ := repository.UserHasAccessToTable(userID, existing.TableID)
		if !hasAccess || perm == "read" {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "access denied"}
		}
		task.UpdatedAt = model.NowMs()
		if err := repository.UpdateTaskDirect(&task); err != nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "conflict", Message: err.Error()}
		}
		s.writeSyncLog(userID, "task", task.ID, "update", &task, task.Version)
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied", ServerVersion: task.Version}

	case "delete":
		task, err := repository.GetTaskByID(op.EntityID)
		if err != nil || task == nil {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied"}
		}
		hasAccess, perm, _ := repository.UserHasAccessToTable(userID, task.TableID)
		if !hasAccess || perm == "read" {
			return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "access denied"}
		}
		repository.DeleteTask(op.EntityID)
		s.writeSyncLog(userID, "task", op.EntityID, "delete", task, task.Version)
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "applied"}

	default:
		return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "unknown operation"}
	}
}

func (s *SyncService) applyShareOp(userID string, op *model.SyncOperation) *model.SyncPushResult {
	return &model.SyncPushResult{EntityID: op.EntityID, Status: "rejected", Message: "share operations must be done via API"}
}

func (s *SyncService) Pull(userID string, cursor int64, limit int) (*model.SyncPullResponse, error) {
	if limit <= 0 || limit > 1000 {
		limit = 500
	}

	var logs []*model.SyncLog
	var err error

	if cursor == 0 {
		// Full sync
		logs, err = repository.GetSyncLogsForFullSync(userID, limit)
	} else {
		logs, err = repository.GetSyncLogsForUser(userID, cursor, limit)
	}

	if err != nil {
		return nil, err
	}

	changes := make([]*model.SyncChange, 0, len(logs))
	var maxCursor int64 = cursor
	for _, l := range logs {
		changes = append(changes, &model.SyncChange{
			Cursor:     l.ID,
			EntityType: l.EntityType,
			EntityID:   l.EntityID,
			Operation:  l.Operation,
			Payload:    l.Payload,
			Version:    l.Version,
			CreatedAt:  l.CreatedAt,
		})
		if l.ID > maxCursor {
			maxCursor = l.ID
		}
	}

	if changes == nil {
		changes = []*model.SyncChange{}
	}

	return &model.SyncPullResponse{
		Changes:    changes,
		NextCursor: maxCursor,
		HasMore:    len(logs) == limit,
	}, nil
}

func (s *SyncService) Status(userID string) (*model.SyncStatusResponse, error) {
	cursor, err := repository.GetLatestSyncCursor(userID)
	if err != nil {
		return nil, err
	}
	return &model.SyncStatusResponse{
		LatestCursor: cursor,
		PendingCount: 0,
	}, nil
}

func (s *SyncService) writeSyncLog(userID, entityType, entityID, operation string, entity interface{}, version int) {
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

var ErrAccessDenied = errors.New("access denied")
