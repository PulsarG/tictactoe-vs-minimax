package datasource

import (
	"context"
	"errors"
	"fmt"
	"log"
	"tictactoe-vs-minimax/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStorage struct {
	pool *pgxpool.Pool
}

func NewPostgresStorage(ctx context.Context, connString string) (*PostgresStorage, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, fmt.Errorf("Error create pool pgx: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("DB not access: %w", err)
	}
	initQuery := `
	CREATE TABLE IF NOT EXISTS games (
		id UUID PRIMARY KEY,
		board INTEGER[] NOT NULL,
		status VARCHAR(60) NOT NULL,
		player1_id VARCHAR(60) NOT NULL,
		player2_id VARCHAR(60) NOT NULL,
		vs_computer BOOLEAN NOT NULL,
		symbols JSONB NOT NULL
	);
	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY,
		login VARCHAR(100) UNIQUE NOT NULL,
		password TEXT NOT NULL
		);`

	if _, err := pool.Exec(ctx, initQuery); err != nil {
		return nil, fmt.Errorf("Error init table: %w", err)
	}
	return &PostgresStorage{pool: pool}, nil
}

func (p *PostgresStorage) Close() {
	p.pool.Close()
}

func (p *PostgresStorage) Create(g domain.Game) (domain.Game, error) {
	g.ID = uuid.NewString()
	query := `INSERT INTO games (id, board, status, player1_id, player2_id, vs_computer, symbols) 
	VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := p.pool.Exec(context.Background(), query, g.ID, g.Board, g.Status, g.Player1ID, g.Player2ID, g.VsComputer, g.Symbols)
	log.Println(err)
	if err != nil {
		return domain.Game{}, err
	}
	return g, nil
}

func (p *PostgresStorage) Get(id string) (domain.Game, error) {
	query := `SELECT id::text, board, status, player1_id, player2_id, vs_computer, symbols FROM games WHERE id = $1`
	rows, err := p.pool.Query(context.Background(), query, id)
	if err != nil {
		return domain.Game{}, err
	}

	game, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Game])
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Game{}, domain.ErrNotFound
	}
	/*
		if err != nil {
			return domain.UserData{}, err
		}
	*/
	return game, nil
}

func (p *PostgresStorage) Update(g domain.Game) error {
	query := `UPDATE games 
	SET board = $1, status = $2, player2_id = $3, symbols = $4
	WHERE id = $5`

	cmdTag, err := p.pool.Exec(context.Background(), query, g.Board, g.Status, g.Player2ID, g.Symbols, g.ID)
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (p *PostgresStorage) GetAvailableGames() ([]domain.Game, error) {
	query := `SELECT id::text, board, status, player1_id, player2_id, vs_computer, symbols FROM games WHERE status = $1`
	rows, err := p.pool.Query(context.Background(), query, domain.StatusWaiting)
	if err != nil {
		return nil, err
	}
	games, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Game])
	if err != nil {
		return nil, err
	}
	if games == nil {
		games = []domain.Game{}
	}
	return games, nil
}

func (p *PostgresStorage) CreateUser(u domain.User) error {
	query := `INSERT INTO users (id, login, password) VALUES ($1, $2, $3)`
	_, err := p.pool.Exec(context.Background(), query, u.ID, u.Login, u.Password)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrUserAlreadyExists
		}
		return err
	}
	return nil
}
func (p *PostgresStorage) GetUserByLogin(login string) (domain.User, error) {
	query := `SELECT id::text, login, password FROM users WHERE login = $1`
	rows, err := p.pool.Query(context.Background(), query, login)
	if err != nil {
		return domain.User{}, err
	}
	u, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return u, err
}

func (p *PostgresStorage) GetUserByID(id string) (domain.User, error) {
	query := `SELECT id::text, login, password FROM users WHERE id = $1`
	rows, err := p.pool.Query(context.Background(), query, id)
	if err != nil {
		return domain.User{}, err
	}
	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, domain.ErrNotFound
	}
	return user, err
}
