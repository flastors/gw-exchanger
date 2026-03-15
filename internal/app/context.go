package app

import (
	"context"
	"flag"
	"fmt"
	"github.com/flastors/gw-exchanger/internal/app/migration"
	"github.com/flastors/gw-exchanger/internal/config"
	"github.com/flastors/gw-exchanger/internal/service"
	"github.com/flastors/gw-exchanger/internal/storages/postgres"
	"github.com/flastors/gw-exchanger/pkg/logging"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	rpc "github.com/flastors/gw-exchanger/internal/grpc"

	"google.golang.org/grpc"
)

type Context struct{}

func NewContext() *Context {
	return &Context{}
}

func (c *Context) Run() {
	// Создаем контекст, который будет отменен при получении сигнала прерывания
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Читаем флаги и загружаем конфигурацию
	var configPath string
	flag.StringVar(&configPath, "c", "config.env", "path to config file")
	flag.Parse()
	cfg := config.MustGet(configPath)

	// Инициализируем логгер
	logger, err := logging.New(cfg.Logging.Level, cfg.Logging.File)
	if err != nil {
		log.Fatal("failed to init logger: ", err)
	}
	defer logger.Close()

	// Запускаем миграции
	logger.Info(ctx, "running database migrations")
	migrationErr := migration.RunPostgresMigrations(ctx, migration.MakeDSN(cfg.Storage), logger)
	if migrationErr != nil {
		logger.Error(ctx, "failed to run migrations", migrationErr)
		os.Exit(1)
	}

	// Инициализируем репозиторий и сервис
	repo := postgres.NewRepository(cfg.Storage, logger)
	repoErr := repo.Start(ctx)
	if repoErr != nil {
		logger.Error(ctx, "failed to start repository", repoErr)
		os.Exit(1)
	}
	svc := service.NewExchangeService(repo, logger)

	// Инициализируем gRPC сервер
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(rpc.UnaryLoggerInterceptor(logger)),
	)
	grpcHandler := rpc.NewServer(svc, logger)
	grpcHandler.Register(grpcServer)

	// Запускаем gRPC сервер
	lis, err := net.Listen("tcp", fmt.Sprintf("%s:%s", cfg.Server.GRPC.Host, cfg.Server.GRPC.Port))
	if err != nil {
		logger.Error(ctx, "failed to listen", err)
		os.Exit(1)
	}
	go func() {
		logger.Info(ctx, "gRPC server started", "address", lis.Addr().String())
		if grpcErr := grpcServer.Serve(lis); err != nil {
			logger.Error(ctx, "failed to serve gRPC: ", grpcErr)
		}
	}()

	// Ожидание сигнала прерывания
	<-ctx.Done()
	logger.Info(ctx, "shutting down gracefully, press Ctrl+C again to force")

	// Новый контекст для завершения работы
	ctx = context.Background()
	grpcServer.GracefulStop()
	if err := repo.Stop(ctx); err != nil {
		logger.Error(ctx, "failed to stop repository", err)
	}
}
