-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS availability_products (
    id BIGSERIAL PRIMARY KEY,
    warhouse_id BIGINT NOT NULL,
    suppliers_id BIGINT NOT NULL,
    products_id BIGINT NOT NULL,
    quantity INT NOT NULL,
    section_number INT NOT NULL,
    department_name VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    created_by INT NOT NULL,
    updated_at TIMESTAMPTZ,
    updated_by INT,
    deleted_at TIMESTAMPTZ,
    deleted_by INT
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS availability_products;
-- +goose StatementEnd
