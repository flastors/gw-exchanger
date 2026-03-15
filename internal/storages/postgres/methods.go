package postgres

import (
	"context"
	"errors"
	"github.com/flastors/gw-exchanger/internal/app/errs"
	"github.com/flastors/gw-exchanger/internal/storages"

	"github.com/jackc/pgx/v5"
	"github.com/nullism/bqb"
)

func (c *Connector) GetByCode(ctx context.Context, code string) (*storages.Currency, error) {
	op := "Connector.GetByCode"
	q := bqb.New("SELECT id, code, rate, updated_at").Space("FROM currencies").Space("WHERE code=?", code)
	sql, params, err := q.ToPgsql()
	if err != nil {
		return nil, errs.New(err, errs.ErrInternal, "failed to build SQL query", op)
	}
	c.logger.Debug(ctx, "Executing SQL query", "sql", sql, "argument_count", len(params), "arguments", params)
	currency := &storages.Currency{}
	err = c.Client.QueryRow(ctx, sql, params...).Scan(&currency.ID, &currency.Code, &currency.Rate, &currency.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(err, errs.ErrNotFound, "currency not found", op)
		}
		return nil, errs.New(err, errs.ErrInternal, "failed to execute SQL query", op)
	}
	return currency, nil
}

func (c *Connector) GetAll(ctx context.Context) ([]*storages.Currency, error) {
	op := "Connector.GetAll"
	q := bqb.New("SELECT id, code, rate, updated_at").Space("FROM currencies")
	sql, params, err := q.ToSql()
	if err != nil {
		return nil, errs.New(err, errs.ErrInternal, "failed to build SQL query", op)
	}
	c.logger.Debug(ctx, "Executing SQL query", "sql", sql, "argument_count", len(params), "arguments", params)
	rows, err := c.Client.Query(ctx, sql)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.New(err, errs.ErrNotFound, "currencies not found", op)
		}
		return nil, errs.New(err, errs.ErrInternal, "failed to execute SQL query", op)
	}
	defer rows.Close()
	var currencies []*storages.Currency
	for rows.Next() {
		currency := &storages.Currency{}
		err = rows.Scan(&currency.ID, &currency.Code, &currency.Rate, &currency.UpdatedAt)
		if err != nil {
			return nil, errs.New(err, errs.ErrInternal, "failed to scan row", op)
		}
		currencies = append(currencies, currency)
	}
	return currencies, nil
}

func (c *Connector) UploadTestData(ctx context.Context) error {
	op := "Connector.UploadTestData"
	q := bqb.New(
		"INSERT INTO currencies (code, rate, updated_at) VALUES",
	).Space(
		"(?, ?, NOW()),", "USD", 1.0,
	).Space(
		"(?, ?, NOW()),", "EUR", 0.85,
	).Space(
		"(?, ?, NOW())", "RUB", 80.0,
	).Space("ON CONFLICT (code) DO UPDATE SET rate = EXCLUDED.rate, updated_at = EXCLUDED.updated_at")
	sql, params, err := q.ToPgsql()
	if err != nil {
		return errs.New(err, errs.ErrInternal, "failed to build SQL query", op)
	}
	c.logger.Debug(ctx, "Executing SQL query", "sql", sql, "argument_count", len(params), "arguments", params)
	_, err = c.Client.Exec(ctx, sql, params...)
	if err != nil {
		return errs.New(err, errs.ErrInternal, "failed to execute SQL query", op)
	}
	return nil
}
