-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS suppliers(
    id bigserial PRIMARY KEY,
    name CHARACTER VARYING(255) NOT NULL,
    address CHARACTER VARYING(255) NOT NULL,
    phone1 CHARACTER VARYING(20) NOT NULL CHECK (phone1 ~ '^\+?[0-9]{10,15}$'),
    phone2 CHARACTER VARYING(20) CHECK (phone2 ~ '^\+?[0-9]{10,15}$' OR phone2 IS NULL),
    lat CHARACTER VARYING(50) NOT NULL,
    lon CHARACTER VARYING(50) NOT NULL,
    status INTEGER NOT NULL CHECK (status BETWEEN 1 AND 4),
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by INTEGER,
    deleted_at TIMESTAMP WITH TIME ZONE,
    deleted_by INTEGER
);

CREATE INDEX idx_suppliers_status ON suppliers(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_suppliers_name ON suppliers(name) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS supplier_products(
    id bigserial PRIMARY KEY,
    supplier_id BIGINT NOT NULL REFERENCES suppliers(id),
    products_id BIGINT NOT NULL,
    quantity INTEGER NOT NULL CHECK (quantity >= 0),
    price BIGINT NOT NULL CHECK (price >= 0),
    discount_ratio BIGINT NOT NULL CHECK (discount_ratio BETWEEN 0 AND 10000),
    min_order_quantity BIGINT NOT NULL CHECK (min_order_quantity > 0),
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by INTEGER,
    deleted_at TIMESTAMP WITH TIME ZONE,
    deleted_by INTEGER
);

CREATE INDEX idx_supplier_products_supplier ON supplier_products(supplier_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_supplier_products_product ON supplier_products(products_id) WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS supplier_products;
DROP TABLE IF EXISTS suppliers;
-- +goose StatementEnd