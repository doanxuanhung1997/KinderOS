// Command api is the single deployable for KinderOS (ADR-009: modular
// monolith). It wires every layer via constructor injection (architecture §22)
// and serves the /web-api/v1 and /mobile-api/v1 route groups. There is no
// separate identity-api or admin-api in MVP (ADR-009/ADR-010).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"kinderos/internal/appctx"
	"kinderos/internal/config"
	"kinderos/internal/controller/identity_api"
	"kinderos/internal/controller/mobile_api"
	"kinderos/internal/controller/web_api"
	"kinderos/internal/domain/identity"
	"kinderos/internal/domain/school"
	"kinderos/internal/infrastructure/database"
	"kinderos/internal/infrastructure/redis"
	"kinderos/internal/middleware"
	postgresrepo "kinderos/internal/repository/postgres"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("fatal", slog.Any("error", err))
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	// Pick the env file by APP_ENV (dev vs prod) and load it into the process
	// environment. Missing file is a no-op; real environment variables always
	// take precedence over the file.
	if err := config.LoadDotenv(config.DotenvPathFor(os.Getenv("APP_ENV"))); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx := context.Background()

	// --- Infrastructure -----------------------------------------------------
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if rdb, err := redis.New(ctx, cfg.RedisURL); err != nil {
		logger.Warn("redis unavailable; continuing without cache/queue", slog.Any("error", err))
	} else {
		defer func() { _ = rdb.Close() }()
	}

	// --- Repositories (postgres implementations) ----------------------------
	membershipRepo := postgresrepo.NewMembershipRepository(pool)
	schoolRepo := postgresrepo.NewSchoolRepository(pool)
	userRepo := postgresrepo.NewUserRepository(pool)
	// txManager plugs into multi-repository workflows (e.g. payment recording,
	// lead conversion) as those services are implemented (architecture §23).
	_ = database.NewTxManager(pool)

	// --- Domain services (share across API groups, architecture §18) --------
	verifier := identity.NewVerifier(cfg.JWTSecret)
	issuer := identity.NewIssuer(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	membershipSvc := identity.NewMembershipService(membershipRepo)
	authSvc := identity.NewAuthService(userRepo, issuer)
	schoolSvc := school.NewService(schoolRepo)

	// --- Controllers --------------------------------------------------------
	authController := identity_api.NewAuthController(authSvc)
	schoolController := web_api.NewSchoolController(schoolSvc)

	// --- Middleware (constrained acting roles per group, ADR-011) -----------
	authMW := middleware.Auth(verifier)
	webTenant := middleware.Tenant(membershipSvc, appctx.RoleOwner, appctx.RoleAdmin)
	mobileTenant := middleware.Tenant(membershipSvc, appctx.RoleTeacher, appctx.RoleParent)

	// --- Router -------------------------------------------------------------
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.RequestID(), middleware.Recovery(logger), middleware.Logger(logger))

	r.GET("/healthz", func(c *gin.Context) {
		if err := pool.Ping(c.Request.Context()); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Shared auth group. login/refresh/logout are public; /me uses Auth only
	// (authenticated but no tenant context).
	identity_api.RegisterRoutes(r, identity_api.Deps{
		Auth:       authMW,
		Controller: authController,
	})

	web_api.RegisterRoutes(r, web_api.Deps{
		Auth:   authMW,
		Tenant: webTenant,
		School: schoolController,
	})
	mobile_api.RegisterRoutes(r, mobile_api.Deps{
		Auth:   authMW,
		Tenant: mobileTenant,
	})

	// --- Serve with graceful shutdown ---------------------------------------
	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("http server listening", slog.String("addr", srv.Addr), slog.String("env", cfg.AppEnv))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		return err
	case <-stop:
		logger.Info("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}
