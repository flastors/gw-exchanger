-- +goose Up
-- +goose StatementBegin
ALTER TABLE currencies ADD CONSTRAINT unique_code UNIQUE (code);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE currencies DROP CONSTRAINT IF EXISTS unique_code;
-- +goose StatementEnd
