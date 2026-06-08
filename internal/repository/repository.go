package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"wallet/internal/model"
	"wallet/internal/repository/db"
)

var ErrInsufficientFunds = errors.New("insufficient funds")
var ErrWalletNotFound = errors.New("wallet not found")

type Repository interface {
	CreateWallet(ctx context.Context, id uuid.UUID, balance int64) (model.Wallet, error)
	GetWallet(ctx context.Context, id uuid.UUID) (model.Wallet, error)
	Deposit(ctx context.Context, id uuid.UUID, amount int64) (int64, error)
	Withdraw(ctx context.Context, id uuid.UUID, amount int64) (int64, error)
}

type repo struct {
	q    *db.Queries
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) Repository {
	return &repo{q: db.New(pool), pool: pool}
}

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("db ping: %w", err)
	}
	return pool, nil
}

func (r *repo) CreateWallet(ctx context.Context, id uuid.UUID, balance int64) (model.Wallet, error) {
	w, err := r.q.CreateWallet(ctx, db.CreateWalletParams{
		ID:      id,
		Balance: balance,
	})
	if err != nil {
		return model.Wallet{}, err
	}
	return model.Wallet{ID: w.ID, Balance: w.Balance}, nil
}

func (r *repo) GetWallet(ctx context.Context, id uuid.UUID) (model.Wallet, error) {
	balance, err := r.q.GetWallet(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Wallet{}, ErrWalletNotFound
	}
	if err != nil {
		return model.Wallet{}, err
	}
	return model.Wallet{ID: id, Balance: balance}, nil
}

func (r *repo) Deposit(ctx context.Context, id uuid.UUID, amount int64) (int64, error) {
	balance, err := r.q.DepositWallet(ctx, db.DepositWalletParams{ID: id, Balance: amount})
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrWalletNotFound
	}
	if err != nil {
		return 0, err
	}

	return balance, nil
}

func (r *repo) Withdraw(ctx context.Context, id uuid.UUID, amount int64) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := r.q.WithTx(tx)

	balance, err := qtx.GetWalletForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrWalletNotFound
	}
	if err != nil {
		return 0, err
	}
	if balance < amount {
		return 0, ErrInsufficientFunds
	}

	newBalance, err := qtx.WithdrawWallet(ctx, db.WithdrawWalletParams{ID: id, Balance: amount})
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("commit tx: %w", err)
	}
	return newBalance, nil
}
