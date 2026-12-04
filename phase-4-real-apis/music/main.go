package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Song struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Artist string `json:"artist"`
	Year   int    `json:"year"`
}

var playlist = []Song{
	{
		ID:     "1",
		Name:   "Blinding Lights",
		Artist: "The Weeknd",
		Year:   2019,
	},
	{
		ID:     "2",
		Name:   "Levitating",
		Artist: "Dua Lipa",
		Year:   2020,
	},
}

func getSongs(c *gin.Context) {
	c.JSON(http.StatusOK, playlist)
}

func createSongs(c *gin.Context) {
	var newSong Song

	if err := c.BindJSON(&newSong); err != nil {
		return
	}
	playlist = append(playlist, newSong)
	c.IndentedJSON(http.StatusCreated, playlist)
}

func returnById(c *gin.Context) {
	id := c.Param("name")

	for _, a := range playlist {
		if a.Name == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Artist not found 😔"})
}

func main() {
	r := gin.Default()
	if err := r.SetTrustedProxies([]string{"192.168.1.1"}); err != nil {
		return
	}

	r.GET("songs", getSongs)
	r.POST("add", createSongs)
	r.GET("song/:name", returnById)
	if err := r.Run("localhost:8080"); err != nil {
		return
	}
}
