package auth

import "fmt"

type Service struct {
	jwtSecret string
}

type Claims struct {
	UserID   string
	TenantID string
}

func NewService(cfg interface{}) *Service {
	return &Service{jwtSecret: "change-me"}
}

func (s *Service) ValidateToken(token string) (*Claims, error) {
	// TODO: Implement JWT validation
	return nil, fmt.Errorf("not implemented")
}
