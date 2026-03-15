package grpc

import (
	"context"
	"github.com/flastors/gw-exchanger/internal/storages"
	"github.com/flastors/gw-exchanger/pkg/logging"

	pb "github.com/flastors/gw-exchange-proto/exchange"
	"google.golang.org/grpc"
)

type ExchangeService interface {
	GetCurrencies(ctx context.Context) ([]*storages.Currency, error)
	GetExchangeRate(ctx context.Context, fromCurrency, toCurrency string) (float32, error)
}

type Server struct {
	pb.UnimplementedExchangeServiceServer
	svc    ExchangeService
	logger *logging.Logger
}

func NewServer(svc ExchangeService, logger *logging.Logger) *Server {
	return &Server{
		svc:    svc,
		logger: logger,
	}
}

func (s *Server) GetExchangeRates(ctx context.Context, req *pb.Empty) (*pb.ExchangeRatesResponse, error) {
	currencies, err := s.svc.GetCurrencies(ctx)
	if err != nil {
		return nil, err
	}

	response := &pb.ExchangeRatesResponse{}
	response.Rates = make(map[string]float32)
	for _, currency := range currencies {
		response.Rates[currency.Code] = currency.Rate
	}
	return response, nil
}

func (s *Server) GetExchangeRateForCurrency(ctx context.Context, req *pb.CurrencyRequest) (*pb.ExchangeRateResponse, error) {
	response := &pb.ExchangeRateResponse{
		ToCurrency:   req.ToCurrency,
		FromCurrency: req.FromCurrency,
	}
	rate, err := s.svc.GetExchangeRate(ctx, req.FromCurrency, req.ToCurrency)
	if err != nil {
		return nil, err
	}
	response.Rate = rate
	return response, nil
}

// Register регистрирует сервер в gRPC
func (s *Server) Register(grpcServer *grpc.Server) {
	pb.RegisterExchangeServiceServer(grpcServer, s)
}
