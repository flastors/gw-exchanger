package service

import (
	"context"
	"github.com/flastors/gw-exchanger/internal/storages"
	"github.com/flastors/gw-exchanger/pkg/logging"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockRepository struct {
	mock.Mock
}

func (m *mockRepository) GetAll(ctx context.Context) ([]*storages.Currency, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*storages.Currency), args.Error(1)
}

func (m *mockRepository) GetByCode(ctx context.Context, code string) (*storages.Currency, error) {
	args := m.Called(ctx, code)
	return args.Get(0).(*storages.Currency), args.Error(1)
}

func TestExchangeService_GetCurrenciesSuccessful(t *testing.T) {
	repo := new(mockRepository)
	logger, _ := logging.New("error", "")

	service := NewExchangeService(repo, logger)
	repo.On("GetAll", mock.Anything).Return([]*storages.Currency{
		{Code: "USD", Rate: 1.0},
		{Code: "EUR", Rate: 0.85},
		{Code: "RUB", Rate: 80.0},
	}, nil).Once()
	ctx := context.Background()
	c, err := service.GetCurrencies(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, c)
	repo.AssertExpectations(t)
}

func TestExchangeService_GetExchangeRateSuccesful(t *testing.T) {
	repo := new(mockRepository)
	logger, _ := logging.New("error", "")

	service := NewExchangeService(repo, logger)
	ctx := context.Background()
	repo.On("GetByCode", mock.Anything, mock.Anything).
		Return(&storages.Currency{Code: "USD", Rate: 1}, nil).Times(1)

	repo.On("GetByCode", mock.Anything, mock.Anything).
		Return(&storages.Currency{Code: "EUR", Rate: 0.85}, nil)

	rate, err := service.GetExchangeRate(ctx, "USD", "EUR")
	assert.NoError(t, err)
	assert.Equal(t, float32(0.85), rate)
	repo.AssertExpectations(t)
}

func TestExchangeService_GetExchangeRateSameCurrency(t *testing.T) {
	repo := new(mockRepository)
	logger, _ := logging.New("error", "")

	service := NewExchangeService(repo, logger)
	ctx := context.Background()

	rate, err := service.GetExchangeRate(ctx, "USD", "USD")
	assert.NoError(t, err)
	assert.Equal(t, float32(1.0), rate)
}

func TestExchangeService_GetExchangeRateFromCurrencyNotFound(t *testing.T) {
	repo := new(mockRepository)
	logger, _ := logging.New("error", "")

	service := NewExchangeService(repo, logger)
	ctx := context.Background()

	rate, err := service.GetExchangeRate(ctx, "AAA", "RUB")
	assert.Error(t, err)
	assert.Equal(t, float32(0), rate)
}

func TestExchangeService_GetExchangeRateToCurrencyNotFound(t *testing.T) {
	repo := new(mockRepository)
	logger, _ := logging.New("error", "")

	service := NewExchangeService(repo, logger)
	ctx := context.Background()

	rate, err := service.GetExchangeRate(ctx, "USD", "AAA")
	assert.Error(t, err)
	assert.Equal(t, float32(0), rate)
}
