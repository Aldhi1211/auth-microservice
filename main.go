package main

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"

	"auth-service/internal/config"
	"auth-service/internal/handler"
	"auth-service/internal/repository"
	"auth-service/internal/service"
)

func main() {
    // Load environment variables
    if err := godotenv.Load(); err != nil {
        log.Println("No .env file found")
    }

    // Koneksi DB (misal MongoDB)
    db := config.ConnectDB() // buat sendiri fungsi ConnectDB

    // ambil collection "users"
    userCollection := db.Collection("users")

    // buat repository dengan collection tersebut
    userRepo := &repository.UserRepository{Collection: userCollection}

    // lalu service & handler
    authService := &service.AuthService{UserRepo: userRepo}
    authHandler := &handler.AuthHandler{AuthService: authService}
    // Fiber App
    app := fiber.New()

    // Routes
    app.Post("/register", authHandler.Register)
    app.Post("/login", authHandler.Login)
    port := os.Getenv("PORT")
    if port == "" {
        port = "3000"
    }

    log.Fatal(app.Listen(":" + port))
}
