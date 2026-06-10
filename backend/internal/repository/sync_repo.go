package repository

import (
	"database/sql"
	"time"

	"github.com/nas-ordertable/backend/internal/database"
	"github.com/nas-ordertable/backend/internal/model"
)

// Refresh Tokens

func SaveRefreshToken(id, userID, tokenHash string, expiresAt int64) error {
	_, err := database.DB.Exec(
		`INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at) VALUES (?, ?, ?, ?, ?)`,
		id, userID, tokenHash, expiresAt, time.Now().UnixMilli(),
	)
	return err
}

func GetRefreshToken(id string) (userID, tokenHash string, expiresAt int64, err error) {
	err = database.DB.QueryRow(
		`SELECT user_id, token_hash, expires_at FROM refresh_tokens WHERE id = ?`, id,
	).Scan(&userID, &tokenHash, &expiresAt)
	return
}

func DeleteRefreshToken(id string) error {
	_, err := database.DB.Exec(`DELETE FROM refresh_tokens WHERE id = ?`, id)
	return err
}

func DeleteUserRefreshTokens(userID string) error {
	_, err := database.DB.Exec(`DELETE FROM refresh_tokens WHERE user_id = ?`, userID)
	return err
}

func CleanExpiredRefreshTokens() {
	database.DB.Exec(`DELETE FROM refresh_tokens WHERE expires_at < ?`, time.Now().UnixMilli())
}

// Table Shares

func CreateShare(share *model.TableShare) error {
	_, err := database.DB.Exec(
		`INSERT INTO table_shares (id, table_id, user_id, permission, created_at) VALUES (?, ?, ?, ?, ?)`,
		share.ID, share.TableID, share.UserID, share.Permission, share.CreatedAt,
	)
	return err
}

func DeleteShare(tableID, userID string) error {
	_, err := database.DB.Exec(`DELETE FROM table_shares WHERE table_id = ? AND user_id = ?`, tableID, userID)
	return err
}

func GetSharesByTable(tableID string) ([]*model.TableShare, error) {
	rows, err := database.DB.Query(
		`SELECT s.id, s.table_id, s.user_id, u.username, u.display_name, s.permission, s.created_at
		 FROM table_shares s JOIN users u ON s.user_id = u.id
		 WHERE s.table_id = ?`, tableID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var shares []*model.TableShare
	for rows.Next() {
		s := &model.TableShare{}
		if err := rows.Scan(&s.ID, &s.TableID, &s.UserID, &s.Username, &s.DisplayName, &s.Permission, &s.CreatedAt); err != nil {
			return nil, err
		}
		shares = append(shares, s)
	}
	return shares, nil
}

func GetShareCount(tableID string) (int, error) {
	var count int
	err := database.DB.QueryRow(`SELECT COUNT(*) FROM table_shares WHERE table_id = ?`, tableID).Scan(&count)
	return count, err
}

// Sync Log

func InsertSyncLog(log *model.SyncLog) (int64, error) {
	result, err := database.DB.Exec(
		`INSERT INTO sync_log (user_id, entity_type, entity_id, operation, payload, version, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		log.UserID, log.EntityType, log.EntityID, log.Operation, log.Payload, log.Version, log.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func GetSyncLogsAfter(userID string, cursor int64, limit int) ([]*model.SyncLog, error) {
	rows, err := database.DB.Query(
		`SELECT id, user_id, entity_type, entity_id, operation, payload, version, created_at
		 FROM sync_log WHERE user_id = ? AND id > ? ORDER BY id ASC LIMIT ?`,
		userID, cursor, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*model.SyncLog
	for rows.Next() {
		l := &model.SyncLog{}
		if err := rows.Scan(&l.ID, &l.UserID, &l.EntityType, &l.EntityID, &l.Operation, &l.Payload, &l.Version, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}

func GetLatestSyncCursor(userID string) (int64, error) {
	var cursor sql.NullInt64
	err := database.DB.QueryRow(
		`SELECT MAX(id) FROM sync_log WHERE user_id = ?`, userID,
	).Scan(&cursor)
	if err != nil {
		return 0, err
	}
	if cursor.Valid {
		return cursor.Int64, nil
	}
	return 0, nil
}

func GetSyncLogsForFullSync(userID string, limit int) ([]*model.SyncLog, error) {
	// Return all entities visible to user: owned tables/tasks + shared tables/tasks
	rows, err := database.DB.Query(
		`SELECT DISTINCT sl.id, sl.user_id, sl.entity_type, sl.entity_id, sl.operation, sl.payload, sl.version, sl.created_at
		 FROM sync_log sl
		 LEFT JOIN tables t ON (sl.entity_type = 'table' AND sl.entity_id = t.id)
		                   OR (sl.entity_type = 'task' AND sl.entity_id IN (SELECT tk.id FROM tasks tk WHERE tk.table_id IN
		                      (SELECT t2.id FROM tables t2 WHERE t2.owner_id = ? OR t2.id IN
		                       (SELECT ts.table_id FROM table_shares ts WHERE ts.user_id = ?))))
		 LEFT JOIN table_shares s ON (sl.entity_type = 'table_share' AND sl.entity_id = s.id)
		 WHERE (sl.user_id = ? AND sl.entity_type IN ('table', 'task'))
		    OR (sl.entity_type = 'table_share' AND s.table_id IN
		        (SELECT t3.id FROM tables t3 WHERE t3.owner_id = ?))
		 ORDER BY sl.id ASC LIMIT ?`,
		userID, userID, userID, userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*model.SyncLog
	for rows.Next() {
		l := &model.SyncLog{}
		if err := rows.Scan(&l.ID, &l.UserID, &l.EntityType, &l.EntityID, &l.Operation, &l.Payload, &l.Version, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}

// Get sync logs for table entities visible to user since a cursor
func GetSyncLogsForUser(userID string, cursor int64, limit int) ([]*model.SyncLog, error) {
	// Get all sync_log entries related to entities the user has access to
	rows, err := database.DB.Query(
		`SELECT sl.id, sl.user_id, sl.entity_type, sl.entity_id, sl.operation, sl.payload, sl.version, sl.created_at
		 FROM sync_log sl
		 WHERE sl.id > ? AND (
		     -- User's own tables
		     (sl.entity_type = 'table' AND sl.entity_id IN (SELECT id FROM tables WHERE owner_id = ?))
		     -- Shared tables
		     OR (sl.entity_type = 'table' AND sl.entity_id IN (SELECT table_id FROM table_shares WHERE user_id = ?))
		     -- Tasks belonging to user's tables (directly owned or shared)
		     OR (sl.entity_type = 'task' AND EXISTS (
		         SELECT 1 FROM tasks tk JOIN tables t ON tk.table_id = t.id
		         WHERE tk.id = sl.entity_id AND (t.owner_id = ? OR t.id IN (SELECT table_id FROM table_shares WHERE user_id = ?))
		     ))
		     -- Share entries for user's tables
		     OR (sl.entity_type = 'table_share' AND EXISTS (
		         SELECT 1 FROM table_shares s JOIN tables t ON s.table_id = t.id
		         WHERE s.id = sl.entity_id AND (t.owner_id = ? OR s.user_id = ?)
		     ))
		 )
		 ORDER BY sl.id ASC LIMIT ?`,
		cursor, userID, userID, userID, userID, userID, userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*model.SyncLog
	for rows.Next() {
		l := &model.SyncLog{}
		if err := rows.Scan(&l.ID, &l.UserID, &l.EntityType, &l.EntityID, &l.Operation, &l.Payload, &l.Version, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, err // Return empty list, not error if no rows
}
