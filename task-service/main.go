package main

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	router.GET("/task", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"saludo": "hola desde el servicio task",
		})
	})

	router.GET("/task/read", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"saludo": "todas las cosas de read",
		})
	})

	server := &http.Server{
		Addr:    "0.0.0.0:3001",
		Handler: router,
	}

	fmt.Println("Servidor levantado con exito")
	err := server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		slog.Error("Error", "Servidor", err)
	}

}
