package handlers

import (
	"be-gin-pg/internal/helpers"
	"be-gin-pg/internal/repository"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateTodoInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}

func CreateTodoHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {

		var input CreateTodoInput

		if err := c.ShouldBindJSON(&input); err != nil {

			slog.Warn(
				"validation failed",
				"error", err.Error(),
			)

			helpers.Error(
				c,
				http.StatusBadRequest,
				"Validation Failed",
				err.Error(),
			)
			return
		}

		todo, err := repository.CreateTodo(pool, input.Title, input.Completed)

		if err != nil {

			slog.Error(
				"failed to create todo",
				"error", err.Error(),
			)

			helpers.Error(
				c,
				http.StatusInternalServerError,
				"Unable to create todo",
				err.Error(),
			)
			return
		}

		slog.Info(
			"todo created",
		)

		helpers.Success(
			c,
			http.StatusCreated,
			"Todo created successfully",
			todo,
		)
	}
}
