-- +goose Up
CREATE TABLE urls (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code VARCHAR(15),
    original_url VARCHAR(512)
);

-- +goose Down
DROP TABLE IF EXISTS urls;
