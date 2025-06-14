-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS roles_permissions (
    id bigserial PRIMARY KEY,
    role_id INTEGER NOT NULL,
    permission INTEGER NOT NULL,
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
DROP TABLE IF EXISTS roles_permissions;

-- +goose StatementEnd
