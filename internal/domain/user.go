package domain

import "errors"

var (
	ErrUserAlreadyExists = errors.New("Login is used")
	ErrInvalidAuth       = errors.New("Invalid log or pass")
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
	SignIn(authHeader string) (string, error)
}
