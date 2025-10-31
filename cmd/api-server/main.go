package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/your-org/microseg/internal/config"
	"github.com/your-org/microseg/internal/database"
	"github.com/your-org/microseg/internal/handlers"
	"github.com/your-org/microseg/internal/middleware"
	"github.com/your-org/microseg/pkg/api"
	"github.com/your-org/microseg/pkg/audit"
	"github.com/your-org/microseg/pkg/auth"
	"github.com/your-org/microseg/pkg/observability"
	"github.com/your-org/microseg/pkg/policy"
	"github.com/your-org/microseg/pkg/tenant"
)

var (
	version   = "dev"
	buildTime = "unknown"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "microseg-api",
		Short: "Microsegmentation API Server",
		Long:  "API server for managing multi-tenant microsegmentation platform",
		Run:   runServer,
	}

	rootCmd.PersistentFlags().String("config", "", "config file (default is /etc/microseg/config.yaml)")
	rootCmd.PersistentFlags().String("port", "8080", "server port")
	rootCmd.PersistentFlags().String("db-host", "localhost", "database host")
	rootCmd.PersistentFlags().String("db-port", "5432", "database port")
	rootCmd.PersistentFlags().String("db-name", "microseg", "database name")
	rootCmd.PersistentFlags().String("db-user", "microseg", "database user")
	rootCmd.PersistentFlags().String("db-password", "", "database password")
	rootCmd.PersistentFlags().String("log-level", "info", "log level (debug, info, warn, error)")

	viper.BindPFlags(rootCmd.PersistentFlags())
	viper.AutomaticEnv()
	viper.SetEnvPrefix("MICROSEG")

	// Subcommands
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newMigrateCmd())

	if err := rootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}

func runServer(cmd *cobra.Command, args []string) {
	// Initialize logger
	initLogger()

	log.WithFields(log.Fields{
		"version":   version,
		"buildTime": buildTime,
	}).Info("Starting Microsegmentation API Server")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize Kubernetes clients
	k8sClient, err := config.NewKubernetesClient()
	if err != nil {
		log.Fatalf("Failed to create Kubernetes client: %v", err)
	}

	// Initialize services
	auditService := audit.NewService(db)
	authService := auth.NewService(cfg.Auth)
	tenantService := tenant.NewService(db, k8sClient)
	policyService := policy.NewService(db, k8sClient)
	obsService := observability.NewService(cfg.Observability)

	// Initialize API server
	apiServer := &api.Server{
		Config:        cfg,
		DB:            db,
		K8sClient:     k8sClient,
		AuditService:  auditService,
		AuthService:   authService,
		TenantService: tenantService,
		PolicyService: policyService,
		ObsService:    obsService,
	}

	// Setup router
	router := setupRouter(apiServer)

	// HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server
	go func() {
		log.Infof("API server listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Info("Server stopped")
}

func setupRouter(server *api.Server) *mux.Router {
	router := mux.NewRouter()

	// Middleware
	router.Use(middleware.RequestID)
	router.Use(middleware.Logger)
	router.Use(middleware.Recovery)
	router.Use(middleware.CORS)
	router.Use(middleware.Metrics)

	// Health endpoints
	router.HandleFunc("/health", handlers.HealthCheck).Methods("GET")
	router.HandleFunc("/ready", handlers.ReadinessCheck(server.DB)).Methods("GET")

	// Metrics endpoint
	router.Handle("/metrics", handlers.MetricsHandler()).Methods("GET")

	// API v1 routes
	v1 := router.PathPrefix("/api/v1").Subrouter()
	v1.Use(middleware.Authentication(server.AuthService))

	// Tenant routes
	tenantHandler := handlers.NewTenantHandler(server.TenantService, server.AuditService)
	v1.HandleFunc("/tenants", tenantHandler.Create).Methods("POST")
	v1.HandleFunc("/tenants", tenantHandler.List).Methods("GET")
	v1.HandleFunc("/tenants/{id}", tenantHandler.Get).Methods("GET")
	v1.HandleFunc("/tenants/{id}", tenantHandler.Update).Methods("PUT")
	v1.HandleFunc("/tenants/{id}", tenantHandler.Delete).Methods("DELETE")
	v1.HandleFunc("/tenants/{id}/workloads", tenantHandler.ListWorkloads).Methods("GET")

	// Policy routes
	policyHandler := handlers.NewPolicyHandler(server.PolicyService, server.AuditService)
	v1.HandleFunc("/tenants/{tenant_id}/policies", policyHandler.Create).Methods("POST")
	v1.HandleFunc("/tenants/{tenant_id}/policies", policyHandler.List).Methods("GET")
	v1.HandleFunc("/tenants/{tenant_id}/policies/{policy_id}", policyHandler.Get).Methods("GET")
	v1.HandleFunc("/tenants/{tenant_id}/policies/{policy_id}", policyHandler.Update).Methods("PUT")
	v1.HandleFunc("/tenants/{tenant_id}/policies/{policy_id}", policyHandler.Delete).Methods("DELETE")
	v1.HandleFunc("/policies/validate", policyHandler.Validate).Methods("POST")

	// Observability routes
	obsHandler := handlers.NewObservabilityHandler(server.ObsService, server.AuditService)
	v1.HandleFunc("/tenants/{tenant_id}/flows", obsHandler.GetFlows).Methods("GET")
	v1.HandleFunc("/tenants/{tenant_id}/violations", obsHandler.GetViolations).Methods("GET")
	v1.HandleFunc("/tenants/{tenant_id}/topology", obsHandler.GetTopology).Methods("GET")

	// Audit routes
	auditHandler := handlers.NewAuditHandler(server.AuditService)
	v1.HandleFunc("/tenants/{tenant_id}/audit-logs", auditHandler.GetLogs).Methods("GET")
	v1.HandleFunc("/reports/compliance", auditHandler.GenerateComplianceReport).Methods("POST")

	return router
}

func initLogger() {
	logLevel := viper.GetString("log-level")
	level, err := log.ParseLevel(logLevel)
	if err != nil {
		level = log.InfoLevel
	}

	log.SetLevel(level)
	log.SetFormatter(&log.JSONFormatter{
		TimestampFormat: time.RFC3339,
		FieldMap: log.FieldMap{
			log.FieldKeyTime:  "timestamp",
			log.FieldKeyLevel: "level",
			log.FieldKeyMsg:   "message",
		},
	})
	log.SetOutput(os.Stdout)
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Version: %s\n", version)
			fmt.Printf("Build Time: %s\n", buildTime)
		},
	}
}

func newMigrateCmd() *cobra.Command {
	migrateCmd := &cobra.Command{
		Use:   "migrate",
		Short: "Database migration commands",
	}

	migrateCmd.AddCommand(&cobra.Command{
		Use:   "up",
		Short: "Run database migrations",
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := config.Load()
			if err != nil {
				log.Fatalf("Failed to load configuration: %v", err)
			}

			db, err := database.Connect(cfg.Database)
			if err != nil {
				log.Fatalf("Failed to connect to database: %v", err)
			}
			defer db.Close()

			if err := database.RunMigrations(db); err != nil {
				log.Fatalf("Migration failed: %v", err)
			}

			log.Info("Migrations completed successfully")
		},
	})

	migrateCmd.AddCommand(&cobra.Command{
		Use:   "down",
		Short: "Rollback database migrations",
		Run: func(cmd *cobra.Command, args []string) {
			log.Warn("Rolling back migrations...")
			// TODO: Implement rollback
		},
	})

	return migrateCmd
}
