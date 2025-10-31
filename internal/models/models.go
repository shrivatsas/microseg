package models

import (
	"time"
)

// Tenant represents a tenant in the system
type Tenant struct {
	ID        string                 `json:"id" db:"id"`
	TenantID  string                 `json:"tenant_id" db:"tenant_id"`
	Name      string                 `json:"name" db:"name"`
	Email     string                 `json:"email" db:"email"`
	Tier      string                 `json:"tier" db:"tier"`
	Namespace string                 `json:"namespace" db:"namespace"`
	Status    string                 `json:"status" db:"status"`
	Metadata  map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time             `json:"deleted_at,omitempty" db:"deleted_at"`
}

// TenantCreateRequest represents a request to create a new tenant
type TenantCreateRequest struct {
	TenantID string                 `json:"tenant_id" validate:"required,alphanum,min=3,max=32"`
	Name     string                 `json:"name" validate:"required"`
	Email    string                 `json:"email" validate:"required,email"`
	Tier     string                 `json:"tier" validate:"required,oneof=free standard premium"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// Policy represents a network policy
type Policy struct {
	ID          string                 `json:"id" db:"id"`
	TenantID    string                 `json:"tenant_id" db:"tenant_id"`
	Name        string                 `json:"name" db:"name"`
	Description string                 `json:"description" db:"description"`
	PolicyType  string                 `json:"policy_type" db:"policy_type"`
	Spec        map[string]interface{} `json:"spec" db:"spec"`
	Status      string                 `json:"status" db:"status"`
	CreatedAt   time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at" db:"updated_at"`
	CreatedBy   string                 `json:"created_by" db:"created_by"`
}

// PolicyCreateRequest represents a request to create a new policy
type PolicyCreateRequest struct {
	Name        string                 `json:"name" validate:"required"`
	Description string                 `json:"description"`
	PolicyType  string                 `json:"policy_type" validate:"required,oneof=ingress egress"`
	Spec        map[string]interface{} `json:"spec" validate:"required"`
}

// Flow represents a network flow
type Flow struct {
	ID              int64                  `json:"id" db:"id"`
	TenantID        string                 `json:"tenant_id" db:"tenant_id"`
	Timestamp       time.Time              `json:"timestamp" db:"timestamp"`
	SourcePod       string                 `json:"source_pod" db:"source_pod"`
	SourceNamespace string                 `json:"source_namespace" db:"source_namespace"`
	SourceIP        string                 `json:"source_ip" db:"source_ip"`
	SourceIdentity  int                    `json:"source_identity" db:"source_identity"`
	DestPod         string                 `json:"dest_pod" db:"dest_pod"`
	DestNamespace   string                 `json:"dest_namespace" db:"dest_namespace"`
	DestIP          string                 `json:"dest_ip" db:"dest_ip"`
	DestIdentity    int                    `json:"dest_identity" db:"dest_identity"`
	Protocol        string                 `json:"protocol" db:"protocol"`
	Port            int                    `json:"port" db:"port"`
	Verdict         string                 `json:"verdict" db:"verdict"`
	DropReason      string                 `json:"drop_reason,omitempty" db:"drop_reason"`
	BytesSent       int64                  `json:"bytes_sent" db:"bytes_sent"`
	BytesReceived   int64                  `json:"bytes_received" db:"bytes_received"`
	L7Protocol      string                 `json:"l7_protocol,omitempty" db:"l7_protocol"`
	L7Details       map[string]interface{} `json:"l7_details,omitempty" db:"l7_details"`
}

// AuditLog represents an audit log entry
type AuditLog struct {
	ID           int64                  `json:"id" db:"id"`
	TenantID     string                 `json:"tenant_id" db:"tenant_id"`
	Timestamp    time.Time              `json:"timestamp" db:"timestamp"`
	UserID       string                 `json:"user_id" db:"user_id"`
	Action       string                 `json:"action" db:"action"`
	ResourceType string                 `json:"resource_type" db:"resource_type"`
	ResourceID   string                 `json:"resource_id" db:"resource_id"`
	Details      map[string]interface{} `json:"details" db:"details"`
	IPAddress    string                 `json:"ip_address" db:"ip_address"`
	UserAgent    string                 `json:"user_agent" db:"user_agent"`
}

// PolicyViolation represents a policy violation
type PolicyViolation struct {
	ID              int64                  `json:"id" db:"id"`
	TenantID        string                 `json:"tenant_id" db:"tenant_id"`
	Timestamp       time.Time              `json:"timestamp" db:"timestamp"`
	SourcePod       string                 `json:"source_pod" db:"source_pod"`
	SourceNamespace string                 `json:"source_namespace" db:"source_namespace"`
	DestPod         string                 `json:"dest_pod" db:"dest_pod"`
	DestNamespace   string                 `json:"dest_namespace" db:"dest_namespace"`
	Protocol        string                 `json:"protocol" db:"protocol"`
	Port            int                    `json:"port" db:"port"`
	PolicyName      string                 `json:"policy_name" db:"policy_name"`
	ViolationType   string                 `json:"violation_type" db:"violation_type"`
	Severity        string                 `json:"severity" db:"severity"`
	Details         map[string]interface{} `json:"details" db:"details"`
	Acknowledged    bool                   `json:"acknowledged" db:"acknowledged"`
	AcknowledgedBy  string                 `json:"acknowledged_by,omitempty" db:"acknowledged_by"`
	AcknowledgedAt  *time.Time             `json:"acknowledged_at,omitempty" db:"acknowledged_at"`
}

// APIResponse represents a standard API response
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

// APIError represents an API error
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

// PaginationParams represents pagination parameters
type PaginationParams struct {
	Page     int `json:"page"`
	PageSize int `json:"page_size"`
	Total    int `json:"total"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Success    bool               `json:"success"`
	Data       interface{}        `json:"data"`
	Pagination PaginationParams   `json:"pagination"`
	Error      *APIError          `json:"error,omitempty"`
}
