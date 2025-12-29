package routes

import (
	"apk-api/internal/handler"

	"github.com/gin-gonic/gin"
)


func Setup(r *gin.Engine) {
	api := r.Group("/api")

	api.POST("/apks", handler.CreateApk)
	api.GET("/apks", handler.ListApks)
	api.GET("/apks/:id", handler.GetApk)
}
