-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS categories(
    id bigserial PRIMARY KEY,
    name CHARACTER VARYING(255) NOT NULL,
    parent_id BIGINT NOT NULL,
    description TEXT,
    is_archive BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by INTEGER,
    deleted_at TIMESTAMP WITH TIME ZONE,
    deleted_by INTEGER
);
CREATE UNIQUE INDEX IF NOT EXISTS categories_parent_name_uniq ON categories USING btree(parent_id, name)
    WHERE deleted_at IS NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS categories_parent_name_uniq;
DROP TABLE IF EXISTS categories;
-- +goose StatementEnd
