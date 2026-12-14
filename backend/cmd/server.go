package cmd

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"control-financiero-backend/config"
	httpapi "control-financiero-backend/internal/adapters/primary/http"
	chimw "control-financiero-backend/internal/adapters/primary/http/middleware"
	"control-financiero-backend/internal/adapters/secondary/postgres"
	"control-financiero-backend/internal/adapters/secondary/security"
	"control-financiero-backend/internal/core/services"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Inicia el servidor HTTP de la API REST",
	Run: func(cmd *cobra.Command, _ []string) {
		runServer(cmd)
	},
}

func init() {
	serverCmd.Flags().String("addr", "", "dirección de escucha HTTP (default: HTTP_ADDR, :$PORT o :8080)")
	rootCmd.AddCommand(serverCmd)
}

func runServer(cmd *cobra.Command) {
	cfg, err := config.Load(configFile)
	if err != nil {
		fatalf("config: %v", err)
	}
	if addr, _ := cmd.Flags().GetString("addr"); addr != "" {
		cfg.HTTPAddr, cfg.HTTPAddrSource = addr, "--addr"
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL, postgres.Options{
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: time.Hour,
	})
	if err != nil {
		fatalf("db: %v", err)
	}
	defer db.Close()

	authRepo := postgres.NewAuthRepository(db)
	financeRepo := postgres.NewFinanceRepository(db)
	jwtManager := security.NewJWTManager(cfg.JWTSecret, cfg.AccessTTL)
	hasher := security.NewHasher(security.DefaultBcryptCost)
	revocationChecker := chimw.NewRevocationChecker(authRepo)

	authSvc := services.NewAuthService(authRepo, authRepo, authRepo, hasher, jwtManager, cfg.RefreshTTL)
	authSvc.SetLoginAttempts(authRepo)
	authSvc.SetPasswordChange(authRepo, authRepo)
	financeSvc := services.NewFinanceService(financeRepo, hasher)

	cleanupDone := make(chan struct{})
	go runTokenCleanup(ctx, authRepo, cleanupDone)

	router := httpapi.NewRouter(httpapi.RouterOptions{
		Auth:             httpapi.NewAuthHandler(authSvc, jwtManager),
		Finance:          httpapi.NewFinanceHandler(financeSvc),
		JWT:              jwtManager,
		Revocation:       revocationChecker,
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		TrustedProxies:   cfg.TrustedProxies,
		TrustedProxyHops: cfg.TrustedProxyHops,
	})

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		BaseContext:       func(_ net.Listener) context.Context { return ctx },
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("API escuchando en %s (origen: %s)", cfg.HTTPAddr, cfg.HTTPAddrSource)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			fatalf("http: %v", err)
		}
	case <-ctx.Done():
		log.Println("apagando servidor...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown HTTP: %v", err)
		}
		<-cleanupDone
	}
}

func runTokenCleanup(ctx context.Context, repo *postgres.AuthRepository, done chan<- struct{}) {
	defer close(done)
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			purgeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			if _, err := repo.PurgeExpiredRevokedTokens(purgeCtx); err != nil && !errors.Is(err, context.Canceled) {
				log.Printf("limpieza revoked_access_tokens: %v", err)
			}
			if _, err := repo.PurgeOldLoginAttempts(purgeCtx); err != nil && !errors.Is(err, context.Canceled) {
				log.Printf("limpieza login_attempts: %v", err)
			}
			cancel()
		}
	}
}
