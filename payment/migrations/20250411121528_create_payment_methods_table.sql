-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS payment_methods(
    id bigserial PRIMARY KEY,
    name CHARACTER VARYING(255) NOT NULL,
    type CHARACTER VARYING(100) NOT NULL,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by INTEGER,
    deleted_at TIMESTAMP WITH TIME ZONE,
    deleted_by INTEGER
);
CREATE UNIQUE INDEX IF NOT EXISTS payment_methods_name_type_uniq ON payment_methods USING btree(name, type)
    WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS payment_methods_name_type_uniq;
DROP TABLE IF EXISTS payment_methods;
-- +goose StatementEnd 