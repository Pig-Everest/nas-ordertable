package model

type Table struct {
	ID          string `json:"id"`
	OwnerID     string `json:"owner_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	TableDate   string `json:"table_date"`
	SortOrder   int    `json:"sort_order"`
	Color       string `json:"color"`
	IsArchived  bool   `json:"is_archived"`
	Version     int    `json:"version"`
	CreatedAt   int64  `json:"created_at"`
	UpdatedAt   int64  `json:"updated_at"`
	// Populated on list/read
	TaskCount      int            `json:"task_count,omitempty"`
	CompletedCount int            `json:"completed_count,omitempty"`
	Tasks          []*Task        `json:"tasks,omitempty"`
	Shares         []*TableShare  `json:"shares,omitempty"`
}

type CreateTableRequest struct {
	Title       string `json:"title" binding:"required,min=1,max=200"`
	Description string `json:"description" binding:"max=2000"`
	TableDate   string `json:"table_date" binding:"required,min=10,max=16"`
	Color       string `json:"color" binding:"max=20"`
}

type UpdateTableRequest struct {
	Title       string `json:"title" binding:"max=200"`
	Description string `json:"description" binding:"max=2000"`
	Color       string `json:"color" binding:"max=20"`
	IsArchived  *bool  `json:"is_archived"`
	Version     int    `json:"version" binding:"required"`
}

type ShareRequest struct {
	Username   string `json:"username" binding:"required"`
	Permission string `json:"permission" binding:"required,oneof=read write admin"`
}
