package service

import (
	"context"
	"fmt"
	"github.com/flastors/gw-exchanger/internal/app/errs"
	"github.com/flastors/gw-exchanger/internal/storages"
	"github.com/flastors/gw-exchanger/pkg/logging"
)

var exchangeCurrencyCodes = map[string]struct{}{
	"USD": {},
	"EUR": {},
	"RUB": {},
}

type exchangeService struct {
	repo   storages.Repository
	logger *logging.Logger
}

func NewExchangeService(repo storages.Repository, logger *logging.Logger) *exchangeService {
	return &exchangeService{
		repo:   repo,
		logger: logger,
	}
}

func (s *exchangeService) GetCurrencies(ctx context.Context) ([]*storages.Currency, error) {
	s.logger.DebugWithReqID(ctx, "Get all currencies")
	currencies, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return currencies, nil
}

func (s *exchangeService) GetExchangeRate(ctx context.Context, fromCurrency, toCurrency string) (float32, error) {
	op := "exchangeService.GetExchangeRate"
	s.logger.DebugWithReqID(ctx, "Get exchange rates", "from_currency", fromCurrency, "to_currency", toCurrency)

	if _, ok := exchangeCurrencyCodes[fromCurrency]; !ok {
		return 0, errs.New(nil, errs.ErrNotFound, fmt.Sprintf("currency %s not exists", fromCurrency), op)
	}
	if _, ok := exchangeCurrencyCodes[toCurrency]; !ok {
		return 0, errs.New(nil, errs.ErrNotFound, fmt.Sprintf("currency %s not exists", toCurrency), op)
	}

	if toCurrency == fromCurrency {
		return 1.0, nil
	}

	from, err := s.repo.GetByCode(ctx, fromCurrency)
	if err != nil {
		return 0, err
	}

	to, err := s.repo.GetByCode(ctx, toCurrency)
	if err != nil {
		return 0, err
	}

	rate := to.Rate / from.Rate
	return rate, nil

}
