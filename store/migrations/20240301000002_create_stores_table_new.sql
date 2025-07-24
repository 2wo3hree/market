-- +goose Up
-- SQL in this section is executed when the migration is applied

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS stores(
    id bigserial PRIMARY KEY,
    name CHARACTER VARYING(255) NOT NULL,
    address CHARACTER VARYING(255) NOT NULL, 
    phone1 BIGINT NOT NULL,
    phone2 BIGINT NOT NULL,
    lat CHARACTER VARYING(50) NOT NULL,
    lng CHARACTER VARYING(50) NOT NULL,
    status CHARACTER VARYING(50) NOT NULL DEFAULT 'работает',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by INTEGER,
    deleted_at TIMESTAMP WITH TIME ZONE,
    deleted_by INTEGER
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS stores;
-- +goose StatementEnd
