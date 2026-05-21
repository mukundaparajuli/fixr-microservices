package service

import (
	"context"
	"fmt"

	"github.com/mukundaparajuli/fixr/payments/internal/dto"
	"github.com/mukundaparajuli/fixr/payments/internal/repository"
)

type ExchangeRateService struct {
	rateRepo *repository.ExchangeRateRepository
}

func NewExchangeRateService(rateRepo *repository.ExchangeRateRepository) *ExchangeRateService {
	return &ExchangeRateService{
		rateRepo: rateRepo,
	}
}

// SetExchangeRate sets a new exchange rate
func (s *ExchangeRateService) SetExchangeRate(ctx context.Context, nprPerBolt float64) (*dto.ExchangeRate, error) {
	rate, err := s.rateRepo.CreateExchangeRate(ctx, nprPerBolt)
	if err != nil {
		return nil, fmt.Errorf("failed to create exchange rate: %w", err)
	}

	return &dto.ExchangeRate{
		ID:         rate.ID,
		NPRPerBolt: rate.NPRPerBolt,
		CreatedAt:  rate.CreatedAt.String(),
	}, nil
}

// GetExchangeRateHistory retrieves exchange rate history
func (s *ExchangeRateService) GetExchangeRateHistory(ctx context.Context) (*dto.ExchangeRateHistoryResponse, error) {
	rates, err := s.rateRepo.GetExchangeRateHistory(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rate history: %w", err)
	}

	var result []dto.ExchangeRate
	for _, rate := range rates {
		result = append(result, dto.ExchangeRate{
			ID:         rate.ID,
			NPRPerBolt: rate.NPRPerBolt,
			CreatedAt:  rate.CreatedAt.String(),
		})
	}

	return &dto.ExchangeRateHistoryResponse{
		Rates: result,
	}, nil
}
