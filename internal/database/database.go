package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"

	"github.com/your-org/microseg/internal/config"
)

// Connect establishes a database connection
func Connect(cfg config.DatabaseConfig) (*sql.DB, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.Password,
		cfg.Name,
		cfg.SSLMode,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)

	log.WithFields(log.Fields{
		"host": cfg.Host,
		"port": cfg.Port,
		"name": cfg.Name,
	}).Info("Database connection established")

	return db, nil
}

// RunMigrations runs database migrations
func RunMigrations(db *sql.DB) error {
	log.Info("Running database migrations...")

	migrations := []string{
		createTenantsTable,
		createPoliciesTable,
		createFlowsTable,
		createAuditLogsTable,
		createViolationsTable,
		createIndices,
	}

	for i, migration := range migrations {
		log.Infof("Running migration %d/%d", i+1, len(migrations))
		if _, err := db.Exec(migration); err != nil {
			return fmt.Errorf("migration %d failed: %w", i+1, err)
		}
	}

	log.Info("All migrations completed successfully")
	return nil
}

const createTenantsTable = `
CREATE TABLE IF NOT EXISTS tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    tier VARCHAR(32) NOT NULL,
    namespace VARCHAR(64) NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMP
);
`

const createPoliciesTable = `
CREATE TABLE IF NOT EXISTS policies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id VARCHAR(64) NOT NULL REFERENCES tenants(tenant_id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    policy_type VARCHAR(32) NOT NULL,
    spec JSONB NOT NULL,
    status VARCHAR(32) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),
    created_by VARCHAR(255),
    UNIQUE(tenant_id, name)
);
`

const createFlowsTable = `
CREATE TABLE IF NOT EXISTS flows (
    id BIGSERIAL,
    tenant_id VARCHAR(64) NOT NULL,
    timestamp TIMESTAMP NOT NULL,
    source_pod VARCHAR(255),
    source_namespace VARCHAR(64),
    source_ip INET,
    source_identity INTEGER,
    dest_pod VARCHAR(255),
    dest_namespace VARCHAR(64),
    dest_ip INET,
    dest_identity INTEGER,
    protocol VARCHAR(16),
    port INTEGER,
    verdict VARCHAR(16),
    drop_reason VARCHAR(255),
    bytes_sent BIGINT,
    bytes_received BIGINT,
    l7_protocol VARCHAR(32),
    l7_details JSONB,
    PRIMARY KEY (id, timestamp)
) PARTITION BY RANGE (timestamp);
`

const createAuditLogsTable = `
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(64),
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    user_id VARCHAR(255),
    action VARCHAR(64) NOT NULL,
    resource_type VARCHAR(64),
    resource_id VARCHAR(255),
    details JSONB,
    ip_address INET,
    user_agent TEXT
);
`

const createViolationsTable = `
CREATE TABLE IF NOT EXISTS policy_violations (
    id BIGSERIAL PRIMARY KEY,
    tenant_id VARCHAR(64) NOT NULL,
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    source_pod VARCHAR(255),
    source_namespace VARCHAR(64),
    dest_pod VARCHAR(255),
    dest_namespace VARCHAR(64),
    protocol VARCHAR(16),
    port INTEGER,
    policy_name VARCHAR(255),
    violation_type VARCHAR(64),
    severity VARCHAR(16),
    details JSONB,
    acknowledged BOOLEAN DEFAULT FALSE,
    acknowledged_by VARCHAR(255),
    acknowledged_at TIMESTAMP
);
`

const createIndices = `
CREATE INDEX IF NOT EXISTS idx_tenants_tenant_id ON tenants(tenant_id);
CREATE INDEX IF NOT EXISTS idx_tenants_status ON tenants(status);
CREATE INDEX IF NOT EXISTS idx_policies_tenant_id ON policies(tenant_id);
CREATE INDEX IF NOT EXISTS idx_policies_status ON policies(status);
CREATE INDEX IF NOT EXISTS idx_audit_tenant_timestamp ON audit_logs(tenant_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_audit_action ON audit_logs(action);
CREATE INDEX IF NOT EXISTS idx_violations_tenant_timestamp ON policy_violations(tenant_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_violations_acknowledged ON policy_violations(acknowledged) WHERE NOT acknowledged;
`
