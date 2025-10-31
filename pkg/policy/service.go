package policy

import (
	"database/sql"
	"fmt"

	"k8s.io/client-go/kubernetes"
)

type Service struct {
	db        *sql.DB
	k8sClient *kubernetes.Clientset
}

func NewService(db *sql.DB, k8sClient *kubernetes.Clientset) *Service {
	return &Service{db: db, k8sClient: k8sClient}
}

func (s *Service) Create(tenantID string, policy interface{}) error {
	return fmt.Errorf("not implemented")
}

func (s *Service) List(tenantID string) ([]interface{}, error) {
	return nil, fmt.Errorf("not implemented")
}
