-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS warehouses (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    address VARCHAR(255) NOT NULL,
    phone1 BIGINT NOT NULL,
    phone2 BIGINT,
    lat VARCHAR(50) NOT NULL,
    lon VARCHAR(50) NOT NULL,
    status VARCHAR(255) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by INT NOT NULL,
    updated_at TIMESTAMPTZ,
    updated_by INT,
    deleted_at TIMESTAMPTZ,
    deleted_by INT,
    CONSTRAINT valid_status CHECK(status IN('works','closed','quarantine','does not accept'))
);
CREATE UNIQUE INDEX IF NOT EXISTS warehouses_name_address_phone1_uniq ON warehouses USING btree(name, address, phone1)
    WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS warehouses;
-- +goose StatementEnd
