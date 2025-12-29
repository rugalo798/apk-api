package main

import (
	"apk-api/internal/database"
	"apk-api/internal/routes"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	println("Olá")
	database.Connect()

	r := gin.Default()
	routes.Setup(r)

	fmt.Println("SERVER START")
	r.Run(":8080")
}
