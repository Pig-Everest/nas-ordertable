package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nas-ordertable/backend/internal/model"
	"github.com/nas-ordertable/backend/internal/service"
)

type TaskHandler struct {
	svc *service.TaskService
}

func NewTaskHandler(svc *service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

func (h *TaskHandler) ListByTable(c *gin.Context) {
	userID := c.GetString("user_id")
	tableID := c.Param("tableId")

	// Build table detail via table service
	// Actually, let's just use the table service's GetByID which includes tasks
	c.Request.URL.Path = "/api/v1/tables/" + tableID
	c.Set("user_id", userID)

	// Direct approach: Check access and list tasks
	// Instead of redirecting, just return tasks
	ts := service.NewTableService()
	table, err := ts.GetByID(userID, tableID)
	if err != nil || table == nil {
		status := http.StatusNotFound
		code := 40400
		msg := "table not found"
		if err != nil {
			msg = err.Error()
		}
		c.JSON(status, gin.H{"code": code, "message": msg, "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": gin.H{"tasks": table.Tasks}})
}

func (h *TaskHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")
	tableID := c.Param("tableId")

	var req model.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": err.Error(), "data": nil})
		return
	}

	task, err := h.svc.Create(userID, tableID, &req)
	if err != nil {
		status := http.StatusInternalServerError
		code := 50000
		switch err.Error() {
		case "access denied", "read-only access":
			status = http.StatusForbidden
			code = 40300
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": 0, "message": "ok", "data": task})
}

func (h *TaskHandler) Get(c *gin.Context) {
	userID := c.GetString("user_id")
	taskID := c.Param("id")

	task, err := h.svc.GetByID(userID, taskID)
	if err != nil || task == nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 40400, "message": "task not found", "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": task})
}

func (h *TaskHandler) Update(c *gin.Context) {
	userID := c.GetString("user_id")
	taskID := c.Param("id")

	var req model.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": err.Error(), "data": nil})
		return
	}

	task, err := h.svc.Update(userID, taskID, &req)
	if err != nil {
		status := http.StatusInternalServerError
		code := 50000
		switch err.Error() {
		case "task not found", "access denied":
			status = http.StatusNotFound
			code = 40400
		case "read-only access":
			status = http.StatusForbidden
			code = 40300
		case "version conflict":
			status = http.StatusConflict
			code = 40901
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": task})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	userID := c.GetString("user_id")
	taskID := c.Param("id")

	if err := h.svc.Delete(userID, taskID); err != nil {
		status := http.StatusInternalServerError
		code := 50000
		switch err.Error() {
		case "task not found", "access denied":
			status = http.StatusNotFound
			code = 40400
		case "read-only access":
			status = http.StatusForbidden
			code = 40300
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": nil})
}

func (h *TaskHandler) Reorder(c *gin.Context) {
	userID := c.GetString("user_id")

	var req model.ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 40001, "message": err.Error(), "data": nil})
		return
	}

	if err := h.svc.Reorder(userID, &req); err != nil {
		status := http.StatusInternalServerError
		code := 50000
		switch err.Error() {
		case "access denied", "read-only access":
			status = http.StatusForbidden
			code = 40300
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "data": nil})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "ok", "data": nil})
}
