package repository

import (
	"database/sql"
	"errors"

	"github.com/nas-ordertable/backend/internal/database"
	"github.com/nas-ordertable/backend/internal/model"
)

func CreateTask(task *model.Task) error {
	isCompleted := 0
	if task.IsCompleted {
		isCompleted = 1
	}
	_, err := database.DB.Exec(
		`INSERT INTO tasks (id, table_id, title, description, is_completed, priority, sort_order,
		 due_time, completed_at, assigned_to, version, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		task.ID, task.TableID, task.Title, task.Description, isCompleted, task.Priority,
		task.SortOrder, task.DueTime, task.CompletedAt, task.AssignedTo,
		task.Version, task.CreatedAt, task.UpdatedAt,
	)
	return err
}

func GetTaskByID(id string) (*model.Task, error) {
	task := &model.Task{}
	var isCompleted int
	err := database.DB.QueryRow(
		`SELECT id, table_id, title, description, is_completed, priority, sort_order,
		 due_time, completed_at, assigned_to, version, created_at, updated_at
		 FROM tasks WHERE id = ?`, id,
	).Scan(&task.ID, &task.TableID, &task.Title, &task.Description, &isCompleted,
		&task.Priority, &task.SortOrder, &task.DueTime, &task.CompletedAt, &task.AssignedTo,
		&task.Version, &task.CreatedAt, &task.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	task.IsCompleted = isCompleted == 1
	return task, err
}

func ListTasksByTable(tableID string) ([]*model.Task, error) {
	rows, err := database.DB.Query(
		`SELECT id, table_id, title, description, is_completed, priority, sort_order,
		 due_time, completed_at, assigned_to, version, created_at, updated_at
		 FROM tasks WHERE table_id = ? ORDER BY sort_order ASC, created_at ASC`, tableID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*model.Task
	for rows.Next() {
		t := &model.Task{}
		var isCompleted int
		if err := rows.Scan(&t.ID, &t.TableID, &t.Title, &t.Description, &isCompleted,
			&t.Priority, &t.SortOrder, &t.DueTime, &t.CompletedAt, &t.AssignedTo,
			&t.Version, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		t.IsCompleted = isCompleted == 1
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func UpdateTask(task *model.Task) (bool, error) {
	isCompleted := 0
	if task.IsCompleted {
		isCompleted = 1
	}
	result, err := database.DB.Exec(
		`UPDATE tasks SET title = ?, description = ?, is_completed = ?, priority = ?,
		 due_time = ?, completed_at = ?, assigned_to = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ?`,
		task.Title, task.Description, isCompleted, task.Priority,
		task.DueTime, task.CompletedAt, task.AssignedTo,
		task.UpdatedAt, task.ID, task.Version,
	)
	if err != nil {
		return false, err
	}
	rows, _ := result.RowsAffected()
	return rows > 0, nil
}

func UpdateTaskDirect(task *model.Task) error {
	isCompleted := 0
	if task.IsCompleted {
		isCompleted = 1
	}
	_, err := database.DB.Exec(
		`UPDATE tasks SET title = ?, description = ?, is_completed = ?, priority = ?,
		 sort_order = ?, due_time = ?, completed_at = ?, assigned_to = ?, version = ?, updated_at = ?
		 WHERE id = ?`,
		task.Title, task.Description, isCompleted, task.Priority,
		task.SortOrder, task.DueTime, task.CompletedAt, task.AssignedTo,
		task.Version, task.UpdatedAt, task.ID,
	)
	return err
}

func DeleteTask(id string) error {
	_, err := database.DB.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	return err
}

func BatchReorderTasks(tasks []*model.ReorderItem) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, t := range tasks {
		if _, err := tx.Exec(`UPDATE tasks SET sort_order = ?, updated_at = ? WHERE id = ?`,
			t.SortOrder, model.NowMs(), t.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
