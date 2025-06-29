-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users_permissions (
    id bigserial PRIMARY KEY,
    user_id BIGINT NOT NULL,
    group_id INTEGER NOT NULL,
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
DROP TABLE IF EXISTS users_permissions;

-- +goose StatementEnd
