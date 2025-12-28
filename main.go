package main

import (
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"goland/amady/service"
	"log"
	"os"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	db, err := pgx.Connect(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		return
	}
	defer db.Close(context.Background())

	svc := service.New(db)

	r := gin.Default()
	r.POST("/shorten", svc.CreateShortLinkHandle)
	r.GET("/:link/analytics", svc.GetLinksAnalytics)
	r.GET("/:link", svc.ShortLinkRedirect)
	r.Run(":8080")
}
