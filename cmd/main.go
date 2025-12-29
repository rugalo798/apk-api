package main

import (
	"apk-api/internal/database"
	"apk-api/internal/routes"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := database.Connect(); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	routes.Setup(r)

	fmt.Println("SERVER START")
	r.Run(":8080")
}
