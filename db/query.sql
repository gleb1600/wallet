-- name: CreateWallet :one
INSERT INTO wallets (id, balance)
VALUES ($1, $2)
RETURNING id, balance, created_at, updated_at;

-- name: DepositWallet :one
UPDATE wallets
SET balance = balance + $2, updated_at = now()
WHERE id = $1
RETURNING balance;

-- name: WithdrawWallet :one
UPDATE wallets
SET balance = balance - $2, updated_at = now()
WHERE id = $1 AND balance >= $2
RETURNING balance;

-- name: GetWallet :one
SELECT balance FROM wallets WHERE id = $1;

-- name: GetWalletForUpdate :one
SELECT balance FROM wallets WHERE id = $1 FOR UPDATE;
