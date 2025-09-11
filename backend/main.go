package main

import (
	"log"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	config := LoadConfig()

	appCtx := CreateAppContext(config)

	r := setupRouter(appCtx)

	log.Printf("Server starting on port %s", config.Port)
	log.Fatal(r.Run(":" + config.Port))
}

func setupRouter(appCtx *AppContext) *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Requested-With"},
		AllowCredentials: false,
	}))

	SetupRoutes(r, appCtx)

	return r
}

