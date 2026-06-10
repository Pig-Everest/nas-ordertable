package service

import (
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/nas-ordertable/backend/internal/model"
	"github.com/nas-ordertable/backend/internal/repository"
)

type TableService struct{}

func NewTableService() *TableService {
	return &TableService{}
}

func (s *TableService) Create(ownerID string, req *model.CreateTableRequest) (*model.Table, error) {
	now := model.NowMs()
	table := &model.Table{
		ID:          uuid.New().String(),
		OwnerID:     ownerID,
		Title:       req.Title,
		Description: req.Description,
		TableDate:   req.TableDate,
		Color:       req.Color,
		IsArchived:  false,
		Version:     1,
		SortOrder:   0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if table.Color == "" {
		table.Color = "#2196F3"
	}

	if err := repository.CreateTable(table); err != nil {
		return nil, err
	}

	// Write sync log
	s.writeSyncLog(ownerID, "table", table.ID, "create", table, 1)

	return table, nil
}

func (s *TableService) GetByID(userID, tableID string) (*model.Table, error) {
	hasAccess, _, err := repository.UserHasAccessToTable(userID, tableID)
	if err != nil {
		return nil, err
	}
	if !hasAccess {
		return nil, errors.New("not found or access denied")
	}

	table, err := repository.GetTableByID(tableID)
	if err != nil || table == nil {
		return nil, err
	}

	tasks, err := repository.ListTasksByTable(tableID)
	if err != nil {
		return nil, err
	}
	table.Tasks = tasks
	if table.Tasks == nil {
		table.Tasks = []*model.Task{}
	}

	shares, err := repository.GetSharesByTable(tableID)
	if err != nil {
		return nil, err
	}
	table.Shares = shares
	if table.Shares == nil {
		table.Shares = []*model.TableShare{}
	}

	return table, nil
}

func (s *TableService) List(userID, date string, includeArchived bool) ([]*model.Table, error) {
	tables, err := repository.ListTablesByUser(userID, date, includeArchived)
	if err != nil {
		return nil, err
	}
	if tables == nil {
		tables = []*model.Table{}
	}
	return tables, nil
}

func (s *TableService) Update(userID, tableID string, req *model.UpdateTableRequest) (*model.Table, error) {
	table, err := repository.GetTableByID(tableID)
	if err != nil || table == nil {
		return nil, errors.New("table not found")
	}

	hasAccess, perm, err := repository.UserHasAccessToTable(userID, tableID)
	if err != nil || !hasAccess {
		return nil, errors.New("access denied")
	}
	if perm == "read" {
		return nil, errors.New("read-only access")
	}

	// Apply changes
	if req.Title != "" {
		table.Title = req.Title
	}
	if req.Description != "" {
		table.Description = req.Description
	}
	if req.Color != "" {
		table.Color = req.Color
	}
	if req.IsArchived != nil {
		table.IsArchived = *req.IsArchived
	}
	table.Version = req.Version
	table.UpdatedAt = model.NowMs()

	if err := repository.UpdateTable(table); err != nil {
		return nil, err
	}

	// Reload to get new version
	updated, _ := repository.GetTableByID(tableID)

	// Write sync log
	s.writeSyncLog(userID, "table", tableID, "update", updated, updated.Version)

	return updated, nil
}

func (s *TableService) Delete(userID, tableID string) error {
	table, err := repository.GetTableByID(tableID)
	if err != nil || table == nil {
		return errors.New("table not found")
	}
	if table.OwnerID != userID {
		return errors.New("only owner can delete")
	}

	// Write sync log before delete
	s.writeSyncLog(userID, "table", tableID, "delete", table, table.Version)

	return repository.DeleteTable(tableID)
}

func (s *TableService) Share(ownerID, tableID string, req *model.ShareRequest) error {
	table, err := repository.GetTableByID(tableID)
	if err != nil || table == nil {
		return errors.New("table not found")
	}
	if table.OwnerID != ownerID {
		return errors.New("only owner can share")
	}

	targetUser, err := repository.GetUserByUsername(req.Username)
	if err != nil || targetUser == nil {
		return errors.New("user not found")
	}
	if targetUser.ID == ownerID {
		return errors.New("cannot share with yourself")
	}

	// Check if already shared
	hasAccess, _, _ := repository.UserHasAccessToTable(targetUser.ID, tableID)
	if hasAccess {
		return errors.New("already shared with this user")
	}

	now := model.NowMs()
	share := &model.TableShare{
		ID:         uuid.New().String(),
		TableID:    tableID,
		UserID:     targetUser.ID,
		Permission: req.Permission,
		CreatedAt:  now,
	}

	if err := repository.CreateShare(share); err != nil {
		return err
	}

	// Write sync log
	s.writeSyncLog(ownerID, "table_share", share.ID, "create", share, 1)

	return nil
}

func (s *TableService) Unshare(ownerID, tableID, userID string) error {
	table, err := repository.GetTableByID(tableID)
	if err != nil || table == nil {
		return errors.New("table not found")
	}
	if table.OwnerID != ownerID {
		return errors.New("only owner can unshare")
	}

	// Write sync log
	s.writeSyncLog(ownerID, "table_share", tableID+":"+userID, "delete", nil, 0)

	return repository.DeleteShare(tableID, userID)
}

func (s *TableService) writeSyncLog(userID, entityType, entityID, operation string, entity interface{}, version int) {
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
