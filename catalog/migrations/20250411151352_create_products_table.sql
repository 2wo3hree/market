-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS products(
    id bigserial PRIMARY KEY,
    name CHARACTER VARYING(255) NOT NULL,
    description TEXT,
    price INTEGER NOT NULL,
    category_id BIGINT NOT NULL,
    attrributes_id BIGINT NOT NULL,
    quantity INTEGER NOT NULL,
    status CHARACTER VARYING(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by INTEGER,
    deleted_at TIMESTAMP WITH TIME ZONE,
    deleted_by INTEGER
);
CREATE INDEX IF NOT EXISTS products_category_id ON products USING btree(category_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS products_quantity_name ON products USING btree(quantity, name) WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS products_category_id;
DROP INDEX IF EXISTS products_quantity_name;
DROP TABLE IF EXISTS products;
-- +goose StatementEnd

