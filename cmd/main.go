package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5/pgxpool"
	"jobtrack/internal/database"
	"jobtrack/internal/handler"
	"jobtrack/internal/middleware"
	"jobtrack/internal/repository"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	app := fiber.New(fiber.Config{
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	})

	connStr := "postgres://" +
		os.Getenv("DB_USER") + ":" +
		os.Getenv("DB_PASSWORD") + "@" +
		os.Getenv("DB_HOST") + ":" +
		os.Getenv("DB_PORT") + "/" +
		os.Getenv("DB_NAME") + "?sslmode=disable"

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		log.Fatalf("gagal membuat connection pool: %v\n", err)
	}
	defer pool.Close()

	pool.Config().MaxConns = 25
	pool.Config().MinConns = 5
	pool.Config().MaxConnLifetime = 30 * time.Minute
	pool.Config().MaxConnIdleTime = 5 * time.Minute
	pool.Config().HealthCheckPeriod = 1 * time.Minute

	pingCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		log.Fatalf("gagal ping database: %v\n", err)
	}

	if err := database.RunMigrations(ctx, pool, "migrations"); err != nil {
		log.Fatalf("gagal menjalankan migrasi: %v\n", err)
	}

	csrfStore := middleware.NewCSRFStore()
	sessionStore := middleware.NewSessionStore()
	userRepo := repository.NewUserRepository(pool)
	applicationRepo := repository.NewApplicationRepository(pool)
	logsRepo := repository.NewLogsRepository(pool)
	dashboardRepo := repository.NewDashboardRepository(pool)
	authHandler := handler.NewAuthHandler(userRepo, csrfStore, sessionStore)
	dashboardHandler := handler.NewDashboardHandler(dashboardRepo, sessionStore)
	appHandler := handler.NewApplicationHandler(applicationRepo, logsRepo, sessionStore, csrfStore)
	authHandler.RegisterRoutes(app)
	dashboardHandler.RegisterRoutes(app)
	appHandler.RegisterRoutes(app)

	app.Get("/dashboard", authRequired(sessionStore), dashboardHandler.Dashboard)

	go func() {
		addr := ":" + os.Getenv("APP_PORT")
		if err := app.Listen(addr); err != nil && err != http.ErrServerClosed {
			log.Printf("server berhenti: %v\n", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Printf("gagal shutdown server: %v\n", err)
	}
}

func authRequired(sessionStore *middleware.SessionStore) fiber.Handler {
	return func(c fiber.Ctx) error {
		sessionID := c.Cookies(middleware.SessionCookieName())
		if sessionID == "" {
			return c.Redirect().Status(303).To("/login")
		}
		if _, ok := sessionStore.Get(sessionID); !ok {
			return c.Redirect().Status(303).To("/login")
		}
		return c.Next()
	}
}
