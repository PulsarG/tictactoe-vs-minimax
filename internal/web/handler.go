package web

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"tictactoe-vs-minimax/internal/domain"

	"github.com/gin-gonic/gin"
)

type Server struct {
	storage     domain.Storage
	userService domain.UserService
}

func NewServer(storage domain.Storage, us domain.UserService) *Server {
	return &Server{
		storage:     storage,
		userService: us,
	}
}

func NewRouter() *gin.Engine {
	return gin.Default()
}

func (s *Server) RegisterRoutes(r *gin.Engine, authMiddleware *UserAuthenticator) {
	protected := r.Group("")
	protected.Use(authMiddleware.Middleware())
	{
		protected.POST("/game", s.createGameHandler)
		protected.GET("/game/available", s.getAvailableGameHandler)
		protected.POST("/game/:id/join", s.joinGameHandler)
		protected.POST("/game/:id/move", s.makeMoveHandler)
		protected.GET("/game/:id", s.getGameHandler)

		protected.GET("/user/me", s.getCurrentUserHandler)
		protected.GET("/user/:id", s.getUserProfileHandler)
	}
}

// @Tags Game
// @Summary      Create game
// @Description  Creates a new game board
// @Accept       json
// @Produce      json
// @Param        input body InputData true "Game board data"
// @Success      201 {string} string "Created"
// @Failure      400 {object} map[string]string
// @Router       /game [post]
func (s *Server) createGameHandler(c *gin.Context) {
	currentUserID := c.GetString("user_id")
	var req CreateGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Incorrect format for vs_computer bool"})
		return
	}

	game := domain.Game{
		Board:      make([]int, 9),
		Player1ID:  currentUserID,
		VsComputer: req.VsComputer,
		Symbols: map[string]string{
			currentUserID: "X",
		},
	}

	if req.VsComputer {
		game.Player2ID = domain.ComputerID
		game.Symbols[domain.ComputerID] = "O"
		game.Status = "turn: " + currentUserID
	} else {
		game.Status = domain.StatusWaiting
	}
	created, err := s.storage.Create(game)
	if err != nil {
		log.Println(err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creae game"})
		return
	}

	c.JSON(http.StatusCreated, created)
}

func (s *Server) getAvailableGameHandler(c *gin.Context) {
	games, err := s.storage.GetAvailableGames()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error find open games"})
		return
	}
	c.JSON(http.StatusOK, games)
}

func (s *Server) joinGameHandler(c *gin.Context) {
	gameID := c.Param("id")
	currentUserID := c.GetString("user_id")
	game, err := s.storage.Get(gameID)
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game not found"})
		return
	}
	if game.Status != domain.StatusWaiting || game.Player1ID == currentUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cannot join to this game"})
		return
	}
	game.Player2ID = currentUserID
	game.Symbols[currentUserID] = "O"
	game.Status = "turn: " + game.Player1ID
	if err := s.storage.Update(game); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error update game"})
		return
	}
	c.JSON(http.StatusOK, game)
}

// @Tags Game
// @Summary      Next Move
// @Description  Move Minimax
// @Accept       json
// @Produce      json
// @Param        id     path      string      true  "ID игры"
// @Param        input  body      InputData  true  "Состояние доски"
// @Success      201 {string} string "Created"
// @Failure      400 {object} map[string]string
// @Router       /game/{id} [post]
func (s *Server) makeMoveHandler(c *gin.Context) {
	gameID := c.Param("id")
	currentUserID := c.GetString("user_id")

	var input InputBoard
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Incorrect board"})
		return
	}

	game, err := s.storage.Get(gameID)
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game " + gameID + " not found"})
		return
	}

	if game.Status != "turn: "+currentUserID {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "not ur move or game inactive",
			"status": game.Status,
		})
		return
	}

	playerMark := 1
	if currentUserID == game.Player2ID {
		playerMark = 2
	}

	if !domain.IsValidPlayerMove(game.Board, input.Board, playerMark) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":         "Cheat move - error",
			"current_board": game.Board,
		})
		return
	}

	copy(game.Board, input.Board)
	game.Status = domain.EvaluateGameStatus(game)

	if game.VsComputer && game.Status == "turn: "+domain.ComputerID {
		domain.MakeServerMove(game.Board)
		game.Status = domain.EvaluateGameStatus(game)
	}

	if err := s.storage.Update(game); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error update"})
		return
	}

	c.JSON(http.StatusOK, game)
}

func (s *Server) getGameHandler(c *gin.Context) {
	gameID := c.Param("id")
	game, err := s.storage.Get(gameID)
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Game not found"})
		return
	}
	c.JSON(http.StatusOK, game)
}

// @Tags Game
// @Summary      Get Board
// @Description  Show Board from id
// @Accept       json
// @Produce      json
// @Param        id path string true  "ID игры"
// @Success      201 {string} string "Created"
// @Failure      400 {object} map[string]string
// @Router       /game/{id} [get]
func (s *Server) getUserProfileHandler(c *gin.Context) {
	targetUserID := c.Param("id")

	user, err := s.userService.GetUserByID(targetUserID)
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error founr user"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func (s *Server) getCurrentUserHandler(c *gin.Context) {
	currentUserID := c.GetString("user_id")
	user, err := s.userService.GetUserByID(currentUserID)
	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Error found user"})
		return
	}
	c.JSON(http.StatusOK, user)
}

func printBoard(c *gin.Context, b []int) {
	for i := range 9 {
		n := ""
		if i == 0 || i == 3 || i == 6 {
			n = "\n"
		}
		cell := "."
		switch b[i] {
		case 1:
			cell = "X"
		case 2:
			cell = "O"
		}
		c.String(http.StatusOK, fmt.Sprintf(n+"%s ", cell))
	}
}
