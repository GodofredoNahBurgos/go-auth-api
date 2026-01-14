package auth

import (
	"errors"

	appjwt "github.com/godofredonahburgos/go-auth-api/pkg/jwt"
	"github.com/godofredonahburgos/go-auth-api/pkg/password"
)

type Service struct {
	repo *Repository
}

func NewService(r *Repository) *Service {
	return &Service{r}
}

func (s *Service) Register(email, plainPassword string) error {
	hash, err := password.Hash(plainPassword)
	if err != nil {
		return err
	}

	return s.repo.Create(email, hash)
}

func (s *Service) Login(email, plainPassword string) (string, error) {
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if !password.Verify(user.Password, plainPassword) {
		return "", errors.New("invalid credentials")
	}

	token, err := appjwt.Generate(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}
