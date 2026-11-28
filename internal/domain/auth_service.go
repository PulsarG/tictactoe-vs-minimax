package domain

import (
	"encoding/base64"
	"errors"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type userServiceImpl struct {
	repo UserRepository
}

func NewUserService(r UserRepository) UserService {
	return &userServiceImpl{repo: r}
}

func (s *userServiceImpl) RegisterUser(req SignUpRequest) error {
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := User{
		ID:       uuid.NewString(),
		Login:    req.Login,
		Password: string(hashBytes),
	}
	return s.repo.CreateUser(user)
}

func (s *userServiceImpl) ValidateCredentials(login, password string) (string, error) {
	user, err := s.repo.GetUserByLogin(login)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return "", ErrInvalidAuth
		}
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidAuth
	}
	return user.ID, nil
}

type authServiceImpl struct {
	userService UserService
}

func NewAuthService(userService UserService) AuthService {
	return &authServiceImpl{userService: userService}
}

func (a *authServiceImpl) SignUp(req SignUpRequest) (bool, error) {
	if err := a.userService.RegisterUser(req); err != nil {
		return false, err
	}
	return true, nil
}

func (a *authServiceImpl) SignIn(aHeader string) (string, error) {
	const prefix = "Basic "
	if !strings.HasPrefix(aHeader, prefix) {
		return "", ErrInvalidAuth
	}
	encoded := strings.TrimPrefix(aHeader, prefix)
	decodedBytes, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", ErrInvalidAuth
	}
	parts := strings.SplitN(string(decodedBytes), ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", ErrInvalidAuth
	}
	return a.userService.ValidateCredentials(parts[0], parts[1])
}

func (s *userServiceImpl) GetUserByID(id string) (User, error) {
	return s.repo.GetUserByID(id)
}
