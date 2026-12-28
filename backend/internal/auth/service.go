package auth

type Service interface{}

type service struct{}

func New() Service {
	return &service{}
}

func (s *service) loginService() {

}
