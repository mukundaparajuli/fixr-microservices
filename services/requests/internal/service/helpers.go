package service

import (
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
)

func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}

func normalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}

	return &trimmed
}

func normalizeRequiredString(value string) string {
	return strings.TrimSpace(value)
}

func normalizeRequestStatus(status model.RequestStatus) model.RequestStatus {
	if status == "" {
		return model.RequestOpen
	}

	return model.RequestStatus(strings.TrimSpace(string(status)))
}

func isValidRequestStatus(status model.RequestStatus) bool {
	switch status {
	case model.RequestOpen, model.RequestInProgress, model.RequestCompleted, model.RequestCancelled:
		return true
	default:
		return false
	}
}
