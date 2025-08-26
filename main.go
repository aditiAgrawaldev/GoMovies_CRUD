package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

func getMovies(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, movies)
}

func getMovie(c *gin.Context) {
	id := c.Param("id")
	//Now we will search
	for _, movie := range movies {
		if movie.ID == id {
			c.IndentedJSON(http.StatusOK, movie)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "movie not found"})
}

func createMovie(c *gin.Context) {
	var newmovie Movie
	err := c.BindJSON(&newmovie)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	newmovie.ID = fmt.Sprintf("%d", len(movies)+1)
	movies = append(movies, newmovie)
	c.IndentedJSON(http.StatusCreated, newmovie)
}

func updateMovie(c *gin.Context) {
	id := c.Param("id")
	var updatedMovie Movie
	if err := c.BindJSON(&updatedMovie); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	for i, movie := range movies {
		if movie.ID == id {
			updatedMovie.ID = id
			movies[i] = updatedMovie
			c.IndentedJSON(http.StatusOK, movies)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "movie not found"})
}

func deleteMovie(c *gin.Context) {
	id := c.Param("id")
	for i, movie := range movies {
		if movie.ID == id {
			movies = append(movies[:i], movies[i+1:]...)
			c.IndentedJSON(http.StatusOK, movies)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "movie not found"})
}

var movies []Movie

func main() {
	r := gin.Default()

	movies = append(movies, Movie{ID: "1", Isbn: "1", Title: "Movie 1", Director: &Director{FirstName: "John", LastName: "Doe"}})
	movies = append(movies, Movie{ID: "2", Isbn: "2", Title: "Movie 2", Director: &Director{FirstName: "Gon", LastName: "Koe"}})

	r.GET("/movies", getMovies)
	r.GET("/movies/:id", getMovie)
	r.POST("/movies", createMovie)
	r.PUT("/movies/:id", updateMovie)
	r.DELETE("movies/:id", deleteMovie)

	fmt.Println("Server is running on port 8000....")
	r.Run(":8000")
}
