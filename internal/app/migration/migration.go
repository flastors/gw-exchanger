package migration

import (
	"context"
	"fmt"
	"github.com/flastors/gw-exchanger/internal/config"
	"github.com/flastors/gw-exchanger/pkg/logging"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Функция автоматически накатывает миграции, для отката меняю goose.Up на goose.Down и перезапускаю приложение :)
// Либо можно использовать goose CLI инструмент, в .env прописано всё необходимое
func RunPostgresMigrations(ctx context.Context, dsn string, logger *logging.Logger) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	db, err := goose.OpenDBWithDriver("postgres", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := goose.Up(db, "./database/postgresql/migrations"); err != nil {
		if err == goose.ErrAlreadyApplied {
			logger.Info(ctx, "Migrations already up-to-date")
			return nil
		}
		return err
	}
	logger.Info(ctx, "Migrations applied successfully")
	return nil
}

func MakeDSN(cfg config.StorageConfig) string {
	return fmt.Sprintf("postgresql://%s:%s@%s:%s/%s", cfg.PostgresUsername, cfg.PostgresPassword, cfg.PostgresHost, cfg.PostgresPort, cfg.PostgresDatabase)
}
