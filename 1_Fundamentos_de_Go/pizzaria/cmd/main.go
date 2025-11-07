package main

import (
	"pizzaria/internal/data"
	"pizzaria/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	data.LoadPizzas()
	r := gin.Default()
	r.GET("/pizzas", handlers.GetPizzas)
	r.GET("/pizzas/:id", handlers.GetPizzaById)
	r.POST("/pizzas", handlers.PostPizzas)
	r.POST("/pizzas/:id/reviews", handlers.PostReview)
	r.DELETE("/pizzas/:id", handlers.DeletePizzaById)
	r.PUT("/pizzas/:id", handlers.UpdatePizzaById)
	r.Run(":8080")
}
