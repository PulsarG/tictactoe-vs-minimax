package domain

import "errors"

var (
	ErrUserAlreadyExists = errors.New("Login is used")
	ErrInvalidAuth       = errors.New("Invalid log or pass")
	ErrInvalidToken      = errors.New("Invalid of expire token")
)

type User struct {
	ID       string `json:"id" db:"id"`
	Login    string `json:"login" db:"login"`
	Password string `json:"-" db:"password"`
}

type SignUpRequest struct {
	Login    string `json:"login" binding:"required,min=3"`
	Password string `json:"password" binding:"required,min=4"`
}

type JwtRequest struct {
	Login    string `json:"login" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type JwtResponse struct {
	Type         string `json:"type"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
}
type RefreshJwtRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type UserRepository interface {
	CreateUser(user User) error
	GetUserByLogin(login string) (User, error)
	GetUserByID(id string) (User, error)
}

type UserService interface {
	RegisterUser(req SignUpRequest) error
	ValidateCredentials(login, password string) (string, error)
	GetUserByID(id string) (User, error)
}

type AuthService interface {
	SignUp(req SignUpRequest) (bool, error)
	SignIn(req JwtRequest) (JwtResponse, error)
	RefreshAccessToken(refreshToken string) (JwtResponse, error)
	RefreshRefreshToken(refreshToken string) (JwtResponse, error)
}
