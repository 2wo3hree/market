-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS roles (
    id bigserial PRIMARY KEY,
    name CHARACTER VARYING(255) NOT NULL,
    description TEXT,
    is_active BOOLEAN,
    is_default BOOLEAN,
    store_id BIGINT,
    warehouse_id BIGINT,
    suppliers_id BIGINT,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT CURRENT_TIMESTAMP,
        created_by INTEGER NOT NULL,
        updated_at TIMESTAMP
    WITH
        TIME ZONE,
        updated_by INTEGER,
        deleted_at TIMESTAMP
    WITH
        TIME ZONE,
        deleted_by INTEGER
);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS roles;

-- +goose StatementEnd
