package config

import (
	"fmt"

	"github.com/spf13/viper"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

// Config represents the application configuration
type Config struct {
	Server        ServerConfig
	Database      DatabaseConfig
	Auth          AuthConfig
	Observability ObservabilityConfig
	Kubernetes    KubernetesConfig
}

// ServerConfig contains HTTP server configuration
type ServerConfig struct {
	Port            string
	ReadTimeout     int
	WriteTimeout    int
	ShutdownTimeout int
}

// DatabaseConfig contains database configuration
type DatabaseConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
}

// AuthConfig contains authentication configuration
type AuthConfig struct {
	JWTSecret     string
	JWTExpiration int
	OIDCIssuer    string
	OIDCClientID  string
}

// ObservabilityConfig contains observability configuration
type ObservabilityConfig struct {
	HubbleRelayAddress string
	MetricsEnabled     bool
	TracingEnabled     bool
}

// KubernetesConfig contains Kubernetes client configuration
type KubernetesConfig struct {
	InCluster  bool
	Kubeconfig string
}

// Load loads configuration from environment variables and config file
func Load() (*Config, error) {
	cfg := &Config{
		Server: ServerConfig{
			Port:            viper.GetString("port"),
			ReadTimeout:     viper.GetInt("server.read_timeout"),
			WriteTimeout:    viper.GetInt("server.write_timeout"),
			ShutdownTimeout: viper.GetInt("server.shutdown_timeout"),
		},
		Database: DatabaseConfig{
			Host:     viper.GetString("db-host"),
			Port:     viper.GetString("db-port"),
			Name:     viper.GetString("db-name"),
			User:     viper.GetString("db-user"),
			Password: viper.GetString("db-password"),
			SSLMode:  viper.GetString("db.sslmode"),
		},
		Auth: AuthConfig{
			JWTSecret:     viper.GetString("auth.jwt_secret"),
			JWTExpiration: viper.GetInt("auth.jwt_expiration"),
			OIDCIssuer:    viper.GetString("auth.oidc_issuer"),
			OIDCClientID:  viper.GetString("auth.oidc_client_id"),
		},
		Observability: ObservabilityConfig{
			HubbleRelayAddress: viper.GetString("observability.hubble_relay_address"),
			MetricsEnabled:     viper.GetBool("observability.metrics_enabled"),
			TracingEnabled:     viper.GetBool("observability.tracing_enabled"),
		},
		Kubernetes: KubernetesConfig{
			InCluster:  viper.GetBool("kubernetes.in_cluster"),
			Kubeconfig: viper.GetString("kubernetes.kubeconfig"),
		},
	}

	// Set defaults
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}
	if cfg.Database.SSLMode == "" {
		cfg.Database.SSLMode = "disable"
	}

	return cfg, nil
}

// NewKubernetesClient creates a new Kubernetes client
func NewKubernetesClient() (*kubernetes.Clientset, error) {
	var config *rest.Config
	var err error

	if viper.GetBool("kubernetes.in_cluster") {
		// Running inside a Kubernetes cluster
		config, err = rest.InClusterConfig()
	} else {
		// Running outside cluster, use kubeconfig
		kubeconfig := viper.GetString("kubernetes.kubeconfig")
		if kubeconfig == "" {
			kubeconfig = clientcmd.RecommendedHomeFile
		}
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes config: %w", err)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kubernetes client: %w", err)
	}

	return clientset, nil
}
