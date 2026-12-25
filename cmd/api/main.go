package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/rinatkh/homework_go_13/internal/auth"
	"github.com/rinatkh/homework_go_13/internal/httpapi"
	"github.com/rinatkh/homework_go_13/internal/httpapi/handler"
	"github.com/rinatkh/homework_go_13/internal/httpapi/middleware"
	"github.com/rinatkh/homework_go_13/internal/logging"
	"github.com/rinatkh/homework_go_13/internal/repository/memory"
	"github.com/rinatkh/homework_go_13/internal/usecase"
	"github.com/rinatkh/homework_go_13/internal/usecase/authcase"
)

// Компилятор проверяет обе границы ещё до запуска сервера.
var _ handler.NoteUseCase = (*usecase.UseCase)(nil)
var _ handler.AuthUseCase = (*authcase.UseCase)(nil)
var _ usecase.Repository = (*memory.NoteRepository)(nil)
var _ authcase.Repository = (*memory.UserRepository)(nil)

func main() {
	if err := logging.Configure("note-api"); err != nil {
		logging.Fatal("invalid logging configuration", "error", err)
	}
	if err := run(); err != nil {
		logging.Fatal("note-api stopped", "error", err)
	}
}

func run() error {
	secret := os.Getenv("JWT_SECRET")
	if len(secret) < 32 {
		return errors.New("JWT_SECRET должен содержать не менее 32 байт; см. README")
	}
	ttl, err := time.ParseDuration(envOr("TOKEN_TTL", "2h"))
	if err != nil || ttl <= 0 {
		return errors.New("TOKEN_TTL должен быть положительной duration")
	}

	// Composition root предыдущего урока расширился identity/security зависимостями.
	userRepository := memory.NewUserRepository()
	noteRepository := memory.NewNoteRepository()
	passwordHasher := auth.NewBcryptHasher(0)
	tokenManager := auth.NewJWTManager(secret, ttl)
	authUseCase := authcase.New(userRepository, passwordHasher, tokenManager)
	noteUseCase := usecase.New(noteRepository)
	authHandler := handler.NewAuthHandler(authUseCase)
	noteHandler := handler.NewNoteHandler(noteUseCase)
	authMiddleware := middleware.NewAuth(tokenManager)
	router := httpapi.NewRouter(authHandler, noteHandler, authMiddleware)
	server := &http.Server{Addr: envOr("HTTP_ADDR", ":8080"), Handler: router, ReadHeaderTimeout: 5 * time.Second}
	slog.Info("HTTP server starting", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
