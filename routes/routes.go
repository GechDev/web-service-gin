package routes

import (
	"github.com/gin-gonic/gin"
	"web-service-gin/handlers"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/albums", handlers.GetAlbums)
	router.GET("/albums/:id", handlers.GetAlbumByID)
	router.POST("/albums", handlers.PostAlbum)
	router.PUT("/albums/:id", handlers.UpdateAlbum)
	router.DELETE("/albums/:id", handlers.DeleteAlbum)

	return router
}
