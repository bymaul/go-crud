package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bymaul/go-crud/internal/auth"
	"github.com/bymaul/go-crud/internal/comment"
	"github.com/bymaul/go-crud/internal/config"
	"github.com/bymaul/go-crud/internal/database"
	"github.com/bymaul/go-crud/internal/health"
	"github.com/bymaul/go-crud/internal/logger"
	"github.com/bymaul/go-crud/internal/middleware"
	"github.com/bymaul/go-crud/internal/post"
	"github.com/bymaul/go-crud/internal/user"
)

func main() {
	cfg := config.Load()

	logger.Setup(cfg.LogLevel)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	if cfg.MigrateOnStart {
		slog.Info("running migrations on start")
		if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
			slog.Error("migration failed", slog.Any("error", err))
		}
	}

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	userRepo := user.NewRepository(pool)
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	postRepo := post.NewRepository(pool)
	postSvc := post.NewService(postRepo, userRepo)
	postHandler := post.NewHandler(postSvc)

	commentRepo := comment.NewRepository(pool)
	commentSvc := comment.NewService(commentRepo, postRepo)
	commentHandler := comment.NewHandler(commentSvc)

	tokenStore := auth.NewTokenRepository(pool)
	accessExp := auth.ParseDuration(cfg.JWTAccessExpiry)
	refreshExp := auth.ParseDuration(cfg.JWTRefreshExpiry)
	authSvc := auth.NewService(userRepo, userSvc, tokenStore, cfg.JWTSecret, accessExp, refreshExp)
	authHandler := auth.NewHandler(authSvc)

	healthHandler := health.NewHandler(pool)

	requireAuth := auth.RequireAuth(cfg.JWTSecret)
	withAuth := func(h http.HandlerFunc, mws ...func(http.Handler) http.Handler) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var handler http.Handler = http.HandlerFunc(h)
			for i := len(mws) - 1; i >= 0; i-- {
				handler = mws[i](handler)
			}
			handler.ServeHTTP(w, r)
		}
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler.Check)

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)

	mux.HandleFunc("GET /api/v1/users", withAuth(userHandler.List, requireAuth))
	mux.HandleFunc("GET /api/v1/users/{id}", withAuth(userHandler.GetByID, requireAuth))
	mux.HandleFunc("POST /api/v1/users", withAuth(userHandler.Create, requireAuth))
	mux.HandleFunc("PUT /api/v1/users/{id}", withAuth(userHandler.Update, requireAuth))
	mux.HandleFunc("DELETE /api/v1/users/{id}", withAuth(userHandler.Delete, requireAuth, middleware.RequireRole(middleware.RoleAdmin)))

	mux.HandleFunc("GET /api/v1/posts", withAuth(postHandler.List, requireAuth))
	mux.HandleFunc("GET /api/v1/posts/{id}", withAuth(postHandler.GetByID, requireAuth))
	mux.HandleFunc("POST /api/v1/posts", withAuth(postHandler.Create, requireAuth))
	mux.HandleFunc("PUT /api/v1/posts/{id}", withAuth(postHandler.Update, requireAuth))
	mux.HandleFunc("DELETE /api/v1/posts/{id}", withAuth(postHandler.Delete, requireAuth))

	mux.HandleFunc("GET /api/v1/comments", withAuth(commentHandler.ListByPostID, requireAuth))
	mux.HandleFunc("GET /api/v1/comments/{id}", withAuth(commentHandler.GetByID, requireAuth))
	mux.HandleFunc("POST /api/v1/comments", withAuth(commentHandler.Create, requireAuth))
	mux.HandleFunc("PUT /api/v1/comments/{id}", withAuth(commentHandler.Update, requireAuth))
	mux.HandleFunc("DELETE /api/v1/comments/{id}", withAuth(commentHandler.Delete, requireAuth))

	handler := middleware.Chain(
		mux,
		middleware.Recovery,
		middleware.RequestID,
		middleware.Logger,
		middleware.CORS,
	)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server starting", slog.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			slog.Error("server error", slog.Any("error", err))
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server forced to shutdown", slog.Any("error", err))
	}

	slog.Info("server exited")
	os.Exit(0)
}
