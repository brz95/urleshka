-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS links (
    id SERIAL PRIMARY KEY,
    long_link VARCHAR(255),
    short_link VARCHAR(255),
    redirects_count INTEGER DEFAULT 0
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
