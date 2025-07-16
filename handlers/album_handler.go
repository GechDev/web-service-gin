package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"web-service-gin/data"
	"web-service-gin/models"
)

// get /albums
func GetAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, data.Albums)
}

// get /albums/:id
func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	for _, a := range data.Albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

// POST /albums
func PostAlbum(c *gin.Context) {
	var newAlbum models.Album
	if err := c.BindJSON(&newAlbum); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	data.Albums = append(data.Albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

// PUT /albums/:id
func UpdateAlbum(c *gin.Context) {
	id := c.Param("id")
	var updatedAlbum models.Album
	if err := c.BindJSON(&updatedAlbum); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}
	for i, a := range data.Albums {
		if a.ID == id {
			updatedAlbum.ID = id
			data.Albums[i] = updatedAlbum
			c.IndentedJSON(http.StatusOK, updatedAlbum)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

// DELETE /albums/:id
func DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	for i, a := range data.Albums {
		if a.ID == id {
			data.Albums = append(data.Albums[:i], data.Albums[i+1:]...)
			c.IndentedJSON(http.StatusOK, gin.H{"message": "album deleted"})
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}
