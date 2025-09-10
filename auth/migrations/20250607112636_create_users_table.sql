-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS users (
    id bigserial PRIMARY KEY,
    external_id CHARACTER VARYING(255),
    external_type CHARACTER VARYING(255),
    is_blocked BOOLEAN,
    phone1 BIGINT,
    phone1_verified BOOLEAN,
    phone2 BIGINT,
    phone2_verified BOOLEAN,
    email CHARACTER VARYING(255),
    email_verified BOOLEAN,
    password_hash TEXT NOT NULL,
    address CHARACTER VARYING(255),
    username CHARACTER VARYING(255),
    name CHARACTER VARYING(255),
    first_name CHARACTER VARYING(255),
    middle_name CHARACTER VARYING(255),
    last_name CHARACTER VARYING(255),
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

CREATE UNIQUE INDEX IF NOT EXISTS users_external_id_type_uniq ON users USING btree (external_id, external_type)
WHERE username IS NULL AND deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS users_phone1_email_username_uniq ON users USING btree (phone1, email, username)
WHERE external_id IS NULL AND deleted_at IS NULL;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS users_external_id_type_uniq;
DROP INDEX IF EXISTS users_phone1_email_username_uniq;
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
