package api

import (
	"database/sql"

	"k8s.io/client-go/kubernetes"
)

type Server struct {
	Config        interface{}
	DB            *sql.DB
	K8sClient     *kubernetes.Clientset
	AuditService  interface{}
	AuthService   interface{}
	TenantService interface{}
	PolicyService interface{}
	ObsService    interface{}
}
