package service

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"wallet/internal/model"
	"wallet/internal/repository"
)

var (
	ErrInvalidOperation = errors.New("operation type must be DEPOSIT or WITHDRAW")
	ErrInvalidAmount    = errors.New("amount must be > 0")
)

type Service interface {
	CreateWallet(ctx context.Context) (model.Wallet, error)
	GetWallet(ctx context.Context, id uuid.UUID) (model.Wallet, error)
	HandleOperation(ctx context.Context, op model.WalletOperation) (int64, error)
}

type service struct {
	repo repository.Repository
}

func New(repo repository.Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateWallet(ctx context.Context) (model.Wallet, error) {
	return s.repo.CreateWallet(ctx, uuid.New(), 0)
}

func (s *service) GetWallet(ctx context.Context, id uuid.UUID) (model.Wallet, error) {
	return s.repo.GetWallet(ctx, id)
}

func (s *service) HandleOperation(ctx context.Context, op model.WalletOperation) (int64, error) {
	if !op.OperationType.Valid() {
		return 0, ErrInvalidOperation
	}
	if op.Amount <= 0 {
		return 0, ErrInvalidAmount
	}
	if op.OperationType == model.Deposit {
		return s.repo.Deposit(ctx, op.WalletID, op.Amount)
	}
	return s.repo.Withdraw(ctx, op.WalletID, op.Amount)
}
