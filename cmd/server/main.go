package main

import (
	"log"
	"os"
	"server-hub-api/internal/delivery/http"
	"server-hub-api/internal/delivery/http/handler"
	"server-hub-api/internal/infrastructure/database"
	"server-hub-api/internal/infrastructure/repository"
	"server-hub-api/internal/usecase"
)

func main() {
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@newhoryzon.fr:5432/test?sslmode=disable"
	}

	db, err := database.NewPostgresConnection(dsn)
	if err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepositoryPostgres(db)
	userUseCase := usecase.NewUserUsecase(userRepo)
	userHandler := handler.NewUserHandler(userUseCase)

	router := http.NewRouter(userHandler)

	log.Println("Server started on :8080")
	errStart := router.Run(":8080")
	if errStart != nil {
		log.Fatal(errStart)
	}
}
