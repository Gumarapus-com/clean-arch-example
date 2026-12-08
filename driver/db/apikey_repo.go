package db

import (
	"context"
	"database/sql"
	"errors"

	"clean_arch_starter/internal/domain"
)

// Must implement internal/domain/user.go:ApiKeyRepository
type apikeyRepository struct {
	db *sql.DB
}

func NewApikeyRepository(db *sql.DB) *apikeyRepository {
	return &apikeyRepository{db: db}
}

func (repo *apikeyRepository) Create(ctx context.Context, apikey *domain.ApiKey) error {
	query := "INSERT INTO apikey (apikey, user_id) VALUES (?, ?)"
	result, err := repo.db.Exec(query, apikey.Apikey, apikey.UserID)
	if err != nil {
		return domain.ErrInternalServer
	}

	resultId, err := result.LastInsertId()
	if err != nil {
		return domain.ErrInternalServer
	}

	apikey.Id = int(resultId)
	return nil
}

func (repo *apikeyRepository) GetOne(ctx context.Context, apikeyStr string) (*domain.ApiKey, error) {
	query := "SELECT id, apikey, create_time, expire_time, is_revoked, revoke_time, user_id FROM apikey WHERE apikey = ? LIMIT 1"
	rows := repo.db.QueryRow(query, apikeyStr)

	apikey := &domain.ApiKey{}
	err := rows.Scan(
		&apikey.Id,
		&apikey.Apikey,
		&apikey.CreateTime,
		&apikey.ExpireTime,
		&apikey.IsRevoked,
		&apikey.RevokeTime,
		&apikey.UserID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrNotFound
		} else {
			return nil, err
		}
	}
	return apikey, nil
}

func (repo *apikeyRepository) Revoke(ctx context.Context, apikey *domain.ApiKey) error {
	query := "UPDATE apikey SET is_revoked = true, revoke_time = CURRENT_TIMESTAMP WHERE id = ?"

	result, err := repo.db.Exec(query, apikey.Id)
	if err != nil {
		return domain.ErrInternalServer
	}

	n, err := result.RowsAffected()
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrNotFound
		}
		return domain.ErrInternalServer
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
