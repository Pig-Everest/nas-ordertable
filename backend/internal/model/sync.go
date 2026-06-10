package model

// SyncLog entry for incremental sync
type SyncLog struct {
	ID         int64  `json:"id"`
	UserID     string `json:"user_id"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Operation  string `json:"operation"`
	Payload    string `json:"payload"`
	Version    int    `json:"version"`
	CreatedAt  int64  `json:"created_at"`
}

// SyncPushRequest - client pushes local changes
type SyncPushRequest struct {
	Operations []*SyncOperation `json:"operations" binding:"required"`
}

type SyncOperation struct {
	EntityType      string `json:"entity_type" binding:"required"`
	EntityID        string `json:"entity_id" binding:"required"`
	Operation       string `json:"operation" binding:"required"`
	Payload         string `json:"payload" binding:"required"`
	ClientTimestamp int64  `json:"client_timestamp"`
}

type SyncPushResult struct {
	EntityID      string `json:"entity_id"`
	Status        string `json:"status"` // "applied" | "conflict" | "rejected"
	ServerVersion int    `json:"server_version,omitempty"`
	Message       string `json:"message,omitempty"`
}

type SyncPushResponse struct {
	Results []*SyncPushResult `json:"results"`
}

// SyncPullResponse - server sends changes since cursor
type SyncPullResponse struct {
	Changes    []*SyncChange `json:"changes"`
	NextCursor int64         `json:"next_cursor"`
	HasMore    bool          `json:"has_more"`
}

type SyncChange struct {
	Cursor     int64  `json:"cursor"`
	EntityType string `json:"entity_type"`
	EntityID   string `json:"entity_id"`
	Operation  string `json:"operation"`
	Payload    string `json:"payload"`
	Version    int    `json:"version"`
	CreatedAt  int64  `json:"created_at"`
}

type SyncStatusResponse struct {
	LatestCursor  int64 `json:"latest_cursor"`
	PendingCount  int   `json:"pending_count"`
}

// TableShare model
type TableShare struct {
	ID         string `json:"id"`
	TableID    string `json:"table_id"`
	UserID     string `json:"user_id"`
	Username   string `json:"username,omitempty"`
	DisplayName string `json:"display_name,omitempty"`
	Permission string `json:"permission"`
	CreatedAt  int64  `json:"created_at"`
}
