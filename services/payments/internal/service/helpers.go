package service

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
)

func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows) || errors.Is(err, repository.ErrNotFound)
}
