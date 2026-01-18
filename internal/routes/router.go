package routes

import (
	"be-gin-pg/internal/handlers"
	"be-gin-pg/internal/helpers"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ServiceRouter membuat router dan mendaftarkan semua route
func ServiceRouter(pool *pgxpool.Pool) *gin.Engine {
	router := gin.Default()

	router.SetTrustedProxies(nil)

	// health check
	router.GET("/", func(c *gin.Context) {
		helpers.Success(c, 200, "Service UP!", "connected")
	})

	// todo routes
	router.POST("/api/v1/todos", handlers.CreateTodoHandler(pool))

	return router
}
