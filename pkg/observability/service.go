package observability

type Service struct{}

func NewService(cfg interface{}) *Service {
	return &Service{}
}
