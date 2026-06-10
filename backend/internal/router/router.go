package router

import (
	"github.com/gin-gonic/gin"
	"github.com/nas-ordertable/backend/internal/config"
	"github.com/nas-ordertable/backend/internal/handler"
	"github.com/nas-ordertable/backend/internal/middleware"
	"github.com/nas-ordertable/backend/internal/service"
	"github.com/nas-ordertable/backend/internal/ws"
)

func Setup(cfg *config.Config, hub *ws.Hub) *gin.Engine {
	r := gin.Default()

	// Middleware
	r.Use(middleware.CORSMiddleware(cfg.CORSOrigins))
	r.Use(middleware.RateLimitMiddleware())

	// Services
	authSvc := service.NewAuthService(cfg)
	tableSvc := service.NewTableService()
	taskSvc := service.NewTaskService()
	syncSvc := service.NewSyncService()

	// Handlers
	authH := handler.NewAuthHandler(authSvc)
	tableH := handler.NewTableHandler(tableSvc, syncSvc)
	taskH := handler.NewTaskHandler(taskSvc)
	syncH := handler.NewSyncHandler(syncSvc)

	api := r.Group("/api/v1")
	{
		// Auth (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
			auth.POST("/refresh", authH.Refresh)
			auth.POST("/logout", authH.Logout) // Semi-public (needs token to invalidate)
		}

		// Protected routes
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg))
		{
			// Auth - user info
			protected.GET("/auth/me", authH.Me)

			// Tables
			protected.GET("/tables", tableH.List)
			protected.POST("/tables", tableH.Create)
			protected.GET("/tables/:tableId", tableH.Get)
			protected.PUT("/tables/:tableId", tableH.Update)
			protected.DELETE("/tables/:tableId", tableH.Delete)
			protected.POST("/tables/:tableId/share", tableH.Share)
			protected.DELETE("/tables/:tableId/share/:userId", tableH.Unshare)

			// Tasks
			protected.GET("/tables/:tableId/tasks", taskH.ListByTable)
			protected.POST("/tables/:tableId/tasks", taskH.Create)
			protected.GET("/tasks/:id", taskH.Get)
			protected.PUT("/tasks/:id", taskH.Update)
			protected.DELETE("/tasks/:id", taskH.Delete)
			protected.PUT("/tasks/reorder", taskH.Reorder)

			// Sync
			protected.POST("/sync/push", syncH.Push)
			protected.GET("/sync/pull", syncH.Pull)
			protected.GET("/sync/status", syncH.Status)
		}
	}

	// WebSocket endpoint
	r.GET("/ws", func(c *gin.Context) {
		// Manual auth check for WS
		token := c.Query("token")
		if token == "" {
			c.JSON(401, gin.H{"code": 40100, "message": "missing token", "data": nil})
			return
		}
		// Token validation is done inside the hub handler
		// For simplicity, extract user_id from middleware-like logic
		// Actually, let's use an auth service to validate
		userID, err := authSvc.ValidateToken(token)
		if err != nil {
			c.JSON(401, gin.H{"code": 40101, "message": "invalid token", "data": nil})
			return
		}
		hub.HandleWebSocket(c.Writer, c.Request, userID)
	})

	return r
}
