package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	router.GET("/user", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "hola mundo desde gin",
		})
	})

	httpServer := &http.Server{
		Addr:         "0.0.0.0:3000",
		Handler:      router,
		WriteTimeout: time.Second * 5,
		ReadTimeout:  time.Second * 5,
	}

	fmt.Println("Servidor levantado con exito")
	err := httpServer.ListenAndServe()

	if err != nil && err != http.ErrServerClosed {
		fmt.Println("Error al levantar el servidor")
	}

	fmt.Println("hola mundo")
}

// func data() gin.HandlerFunc {
// 	return func(ctx *gin.Context) {

// 		ctx.Next()
// 	}
// }
