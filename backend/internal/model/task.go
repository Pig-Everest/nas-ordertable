package model

type Task struct {
	ID          string  `json:"id"`
	TableID     string  `json:"table_id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	IsCompleted bool    `json:"is_completed"`
	Priority    int     `json:"priority"`
	SortOrder   int     `json:"sort_order"`
	DueTime     *int64  `json:"due_time"`
	CompletedAt *int64  `json:"completed_at"`
	AssignedTo  *string `json:"assigned_to"`
	Version     int     `json:"version"`
	CreatedAt   int64   `json:"created_at"`
	UpdatedAt   int64   `json:"updated_at"`
}

type CreateTaskRequest struct {
	Title       string  `json:"title" binding:"required,min=1,max=500"`
	Description string  `json:"description" binding:"max=5000"`
	Priority    int     `json:"priority" binding:"min=0,max=3"`
	DueTime     *int64  `json:"due_time"`
	AssignedTo  *string `json:"assigned_to"`
}

type UpdateTaskRequest struct {
	Title       string  `json:"title" binding:"max=500"`
	Description string  `json:"description" binding:"max=5000"`
	IsCompleted *bool   `json:"is_completed"`
	Priority    *int    `json:"priority" binding:"omitempty,min=0,max=3"`
	DueTime     *int64  `json:"due_time"`
	AssignedTo  *string `json:"assigned_to"`
	Version     int     `json:"version" binding:"required"`
}

type ReorderRequest struct {
	TableID string         `json:"table_id" binding:"required"`
	Tasks   []*ReorderItem `json:"tasks" binding:"required"`
}

type ReorderItem struct {
	ID        string `json:"id" binding:"required"`
	SortOrder int    `json:"sort_order"`
}
