-- +goose Up
-- +goose StatementBegin
CREATE UNIQUE INDEX idx_unique_long_link ON links(long_link);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
