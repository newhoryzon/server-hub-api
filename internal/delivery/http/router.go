package http

import (
	"server-hub-api/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter(userHandler *handler.UserHandler) *gin.Engine {
	r := gin.Default()

	users := r.Group("/users")
	{
		users.POST("", userHandler.CreateUser)
		users.GET("/:id", userHandler.GetUserByID)
		users.GET("", userHandler.GetUsers)
	}

	return r
}
