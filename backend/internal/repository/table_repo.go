package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/nas-ordertable/backend/internal/database"
	"github.com/nas-ordertable/backend/internal/model"
)

func CreateTable(table *model.Table) error {
	isArchived := 0
	if table.IsArchived {
		isArchived = 1
	}
	_, err := database.DB.Exec(
		`INSERT INTO tables (id, owner_id, title, description, table_date, sort_order, color, is_archived, version, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		table.ID, table.OwnerID, table.Title, table.Description, table.TableDate,
		table.SortOrder, table.Color, isArchived, table.Version, table.CreatedAt, table.UpdatedAt,
	)
	return err
}

func GetTableByID(id string) (*model.Table, error) {
	table := &model.Table{}
	var isArchived int
	err := database.DB.QueryRow(
		`SELECT id, owner_id, title, description, table_date, sort_order, color, is_archived, version, created_at, updated_at
		 FROM tables WHERE id = ?`, id,
	).Scan(&table.ID, &table.OwnerID, &table.Title, &table.Description, &table.TableDate,
		&table.SortOrder, &table.Color, &isArchived, &table.Version, &table.CreatedAt, &table.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	table.IsArchived = isArchived == 1
	return table, err
}

func GetTableByIDAndOwner(id, ownerID string) (*model.Table, error) {
	table := &model.Table{}
	var isArchived int
	err := database.DB.QueryRow(
		`SELECT id, owner_id, title, description, table_date, sort_order, color, is_archived, version, created_at, updated_at
		 FROM tables WHERE id = ? AND owner_id = ?`, id, ownerID,
	).Scan(&table.ID, &table.OwnerID, &table.Title, &table.Description, &table.TableDate,
		&table.SortOrder, &table.Color, &isArchived, &table.Version, &table.CreatedAt, &table.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	table.IsArchived = isArchived == 1
	return table, err
}

func ListTablesByUser(userID, date string, includeArchived bool) ([]*model.Table, error) {
	query := `SELECT DISTINCT t.id, t.owner_id, t.title, t.description, t.table_date, t.sort_order,
	          t.color, t.is_archived, t.version, t.created_at, t.updated_at
	          FROM tables t
	          LEFT JOIN table_shares s ON t.id = s.table_id
	          WHERE (t.owner_id = ? OR s.user_id = ?)`
	args := []interface{}{userID, userID}

	if date != "" {
		query += ` AND t.table_date LIKE ?`
		args = append(args, date+"%")
	}
	if !includeArchived {
		query += ` AND t.is_archived = 0`
	}
	query += ` ORDER BY t.table_date DESC, t.sort_order ASC`

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tables []*model.Table
	for rows.Next() {
		t := &model.Table{}
		var isArchived int
		if err := rows.Scan(&t.ID, &t.OwnerID, &t.Title, &t.Description, &t.TableDate,
			&t.SortOrder, &t.Color, &isArchived, &t.Version, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.IsArchived = isArchived == 1

		// Get task counts
		database.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE table_id = ?`, t.ID).Scan(&t.TaskCount)
		database.DB.QueryRow(`SELECT COUNT(*) FROM tasks WHERE table_id = ? AND is_completed = 1`, t.ID).Scan(&t.CompletedCount)

		tables = append(tables, t)
	}
	return tables, nil
}

func UpdateTable(table *model.Table) error {
	isArchived := 0
	if table.IsArchived {
		isArchived = 1
	}
	result, err := database.DB.Exec(
		`UPDATE tables SET title = ?, description = ?, color = ?, is_archived = ?,
		 version = version + 1, updated_at = ? WHERE id = ? AND version = ?`,
		table.Title, table.Description, table.Color, isArchived,
		table.UpdatedAt, table.ID, table.Version,
	)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("version conflict or not found")
	}
	return nil
}

func UpdateTableDirect(table *model.Table) error {
	isArchived := 0
	if table.IsArchived {
		isArchived = 1
	}
	_, err := database.DB.Exec(
		`UPDATE tables SET title = ?, description = ?, color = ?, is_archived = ?, version = ?, updated_at = ? WHERE id = ?`,
		table.Title, table.Description, table.Color, isArchived, table.Version, table.UpdatedAt, table.ID,
	)
	return err
}

func DeleteTable(id string) error {
	_, err := database.DB.Exec(`DELETE FROM tables WHERE id = ?`, id)
	return err
}

// Checks if user has any access to a table (owner or share)
func UserHasAccessToTable(userID, tableID string) (bool, string, error) {
	// Check owner
	var ownerID string
	err := database.DB.QueryRow(`SELECT owner_id FROM tables WHERE id = ?`, tableID).Scan(&ownerID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, "", nil
		}
		return false, "", err
	}
	if ownerID == userID {
		return true, "admin", nil
	}
	// Check share
	var perm string
	err = database.DB.QueryRow(`SELECT permission FROM table_shares WHERE table_id = ? AND user_id = ?`, tableID, userID).Scan(&perm)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return true, perm, nil
}
