package domain

import (
	"errors"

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

func (s *userServiceImpl) GetUserByID(id string) (User, error) {
	return s.repo.GetUserByID(id)
}

type authServiceImpl struct {
	userService UserService
	jwtProvider *JwtProvider
}

func NewAuthService(userService UserService, jwtProvider *JwtProvider) AuthService {
	return &authServiceImpl{
		userService: userService,
		jwtProvider: jwtProvider,
	}
}

func (a *authServiceImpl) SignUp(req SignUpRequest) (bool, error) {
	if err := a.userService.RegisterUser(req); err != nil {
		return false, err
	}
	return true, nil
}

func (a *authServiceImpl) SignIn(req JwtRequest) (JwtResponse, error) {
	userID, err := a.userService.ValidateCredentials(req.Login, req.Password)
	if err != nil {
		return JwtResponse{}, err
	}
	user := User{ID: userID, Login: req.Login}

	accessToken, err := a.jwtProvider.GenerateAccessToken(user)
	if err != nil {
		return JwtResponse{}, err
	}
	refreshToken, err := a.jwtProvider.GenerateRefreshToken(user)
	if err != nil {
		return JwtResponse{}, err
	}

	return JwtResponse{
		Type:         "Bearer",
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (a *authServiceImpl) RefreshAccessToken(refreshToken string) (JwtResponse, error) {
	valid, err := a.jwtProvider.ValidateRefreshToken(refreshToken)
	if err != nil || !valid {
		return JwtResponse{}, ErrInvalidToken
	}

	userID, err := a.jwtProvider.GetUUIDFromToken(refreshToken)
	if err != nil {
		return JwtResponse{}, ErrInvalidToken
	}

	user, err := a.userService.GetUserByID(userID)
	if err != nil {
		return JwtResponse{}, ErrInvalidToken
	}

	newAccessToken, err := a.jwtProvider.GenerateAccessToken(user)
	if err != nil {
		return JwtResponse{}, err
	}

	return JwtResponse{
		Type:         "Bearer",
		AccessToken:  newAccessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (a *authServiceImpl) RefreshRefreshToken(refreshToken string) (JwtResponse, error) {
	valid, err := a.jwtProvider.ValidateRefreshToken(refreshToken)
	if err != nil || !valid {
		return JwtResponse{}, ErrInvalidToken
	}

	userID, err := a.jwtProvider.GetUUIDFromToken(refreshToken)
	if err != nil {
		return JwtResponse{}, ErrInvalidToken
	}

	user, err := a.userService.GetUserByID(userID)
	if err != nil {
		return JwtResponse{}, ErrInvalidToken
	}

	newAccessToken, err := a.jwtProvider.GenerateAccessToken(user)
	if err != nil {
		return JwtResponse{}, err
	}
	newRefreshToken, err := a.jwtProvider.GenerateRefreshToken(user)
	if err != nil {
		return JwtResponse{}, err
	}

	return JwtResponse{
		Type:         "Bearer",
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}
