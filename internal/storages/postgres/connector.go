package postgres

import (
	"context"
	"fmt"
	"github.com/flastors/gw-exchanger/internal/config"
	"github.com/flastors/gw-exchanger/pkg/client/postgresql"
	"github.com/flastors/gw-exchanger/pkg/logging"
	"github.com/flastors/gw-exchanger/pkg/printer"
)

type Connector struct {
	Client postgresql.Client
	logger *logging.Logger
	cfg    config.StorageConfig
}

func NewRepository(cfg config.StorageConfig, logger *logging.Logger) *Connector {
	return &Connector{
		logger: logger,
		cfg:    cfg,
	}
}

func (c *Connector) Start(ctx context.Context) error {
	postgresClient, err := postgresql.NewClient(
		ctx,
		5,
		postgresql.StorageConfig{
			Host:     c.cfg.PostgresHost,
			Port:     c.cfg.PostgresPort,
			Username: c.cfg.PostgresUsername,
			Password: c.cfg.PostgresPassword,
			Database: c.cfg.PostgresDatabase,
		},
	)
	if err != nil {
		return err
	}
	c.Client = postgresClient

	printer.PrintGreen(fmt.Sprintf("Connect postgres %s:%s", c.cfg.PostgresHost, c.cfg.PostgresPort))

	testDataErr := c.UploadTestData(ctx)
	if testDataErr != nil {
		printer.PrintRed("failed to upload test data", testDataErr)
	} else {
		printer.PrintGreen("test data uploaded successfully")
	}
	return err
}

func (c *Connector) Stop(_ context.Context) error {
	c.Client.Close()
	return nil
}
