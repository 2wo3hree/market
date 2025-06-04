-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS attributes(
    id bigserial PRIMARY KEY,
    name CHARACTER VARYING(255) NOT NULL,
    value CHARACTER VARYING(255) NOT NULL
);
CREATE UNIQUE INDEX IF NOT EXISTS attributes_name_value_uniq ON attributes USING btree(name,value);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS attributes_name_value_uniq;
DROP TABLE IF EXISTS attributes;
-- +goose StatementEnd
