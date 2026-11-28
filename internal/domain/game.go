package domain

import "errors"

var (
	ErrNotFound     = errors.New("запись не найдена")
	ErrGameNotReady = errors.New("Game not active or not your turn")
	ErrCannoJoin    = errors.New("Cannont join to this id game")
	ErrInvalidMove  = errors.New("Incorrect move")
)

const (
	StatusWaiting = "waiting"
	StatusDraw    = "draw"
	ComputerID    = "computer"
)

// UserData
type Game struct {
	ID         string            `json:"id" db:"id"`
	Board      []int             `json:"board" db:"board"`
	Status     string            `json:"status" db:"status"`
	Player1ID  string            `json:"player1_id" db:"player1_id"`
	Player2ID  string            `json:"player2_id" db:"player2_id"`
	VsComputer bool              `json:"vs_computer" db:"vs_computer"`
	Symbols    map[string]string `json:"symbols" db:"symbols"`
}

type Storage interface {
	/*Create(board []int, status string) (UserData, error)
	Get(id string) (UserData, error)
	Update(user UserData) error
	*/
	Create(game Game) (Game, error)
	Get(id string) (Game, error)
	Update(game Game) error
	GetAvailableGames() ([]Game, error)
}
