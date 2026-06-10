package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/nas-ordertable/backend/internal/model"
	"github.com/nas-ordertable/backend/internal/service"
)

type TableHandler struct {
	svc     *service.TableService
	syncSvc *service.SyncService
}

func NewTableHandler(svc *service.TableService, syncSvc *service.SyncService) *TableHandler {
	return &TableHandler{svc: svc, syncSvc: syncSvc}
}

func (h *TableHandler) List(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	archived := c.Query("archived") == "true"

	tables, err := h.svc.List(userID, date, archived)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 50000, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"tables": tables}})
}

func (h *TableHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")
	var req model.CreateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": err.Error(), "data": nil})
		return
	}

	table, err := h.svc.Create(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 50000, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "ok", "data": table})
}

func (h *TableHandler) Get(c *gin.Context) {
	userID := c.GetString("user_id")
	tableID := c.Param("tableId")

	table, err := h.svc.GetByID(userID, tableID)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "not found or access denied" {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"code": 40400, "message": err.Error(), "data": nil})
		return
	}
	if table == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 40400, "message": "table not found", "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": table})
}

func (h *TableHandler) Update(c *gin.Context) {
	userID := c.GetString("user_id")
	tableID := c.Param("tableId")

	var req model.UpdateTableRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": err.Error(), "data": nil})
		return
	}

	table, err := h.svc.Update(userID, tableID, &req)
	if err != nil {
		status := http.StatusInternalServerError
		code := 50000
		switch err.Error() {
		case "table not found", "access denied":
			status = http.StatusNotFound
			code = 40400
		case "read-only access":
			status = http.StatusForbidden
			code = 40300
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "data": nil})
		return
	}

	// Notify via WebSocket about the change
	// (hub notified separately if needed)

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{
		"id":         table.ID,
		"version":    table.Version,
		"updated_at": table.UpdatedAt,
	}})
}

func (h *TableHandler) Delete(c *gin.Context) {
	userID := c.GetString("user_id")
	tableID := c.Param("tableId")

	if err := h.svc.Delete(userID, tableID); err != nil {
		status := http.StatusInternalServerError
		code := 50000
		switch err.Error() {
		case "table not found":
			status = http.StatusNotFound
			code = 40400
		case "only owner can delete":
			status = http.StatusForbidden
			code = 40300
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": nil})
}

func (h *TableHandler) Share(c *gin.Context) {
	userID := c.GetString("user_id")
	tableID := c.Param("tableId")

	var req model.ShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": err.Error(), "data": nil})
		return
	}

	if err := h.svc.Share(userID, tableID, &req); err != nil {
		status := http.StatusInternalServerError
		code := 50000
		switch err.Error() {
		case "user not found", "table not found":
			status = http.StatusNotFound
			code = 40400
		case "only owner can share", "cannot share with yourself", "already shared with this user":
			status = http.StatusBadRequest
			code = 40001
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": nil})
}

func (h *TableHandler) Unshare(c *gin.Context) {
	userID := c.GetString("user_id")
	tableID := c.Param("tableId")
	shareUserID := c.Param("userId")

	if err := h.svc.Unshare(userID, tableID, shareUserID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 50000, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": nil})
}

func getQueryInt(c *gin.Context, key string, defaultVal int) int {
	v := c.Query(key)
	if v == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return i
}
