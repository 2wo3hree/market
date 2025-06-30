-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS warehouses (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    address VARCHAR(255) NOT NULL UNIQUE,
    phone1 BIGINT NOT NULL UNIQUE,
    phone2 BIGINT NOT NULL UNIQUE,
    lat VARCHAR(50) NOT NULL UNIQUE,
    lon VARCHAR(50) NOT NULL UNIQUE,
    status VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by INT NOT NULL,
    updated_at TIMESTAMPTZ,
    updated_by INT,
    deleted_at TIMESTAMPTZ,
    deleted_by INT,
    CONSTRAINT valid_status CHECK(status IN('works','closed','quarantine','does not accept'))
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS warehouses;
-- +goose StatementEnd
