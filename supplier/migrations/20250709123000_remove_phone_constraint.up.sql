-- +goose Up
-- +goose StatementBegin
ALTER TABLE suppliers 
DROP CONSTRAINT IF EXISTS suppliers_phone1_check,
DROP CONSTRAINT IF EXISTS suppliers_phone2_check;

ALTER TABLE suppliers
ALTER COLUMN phone1 TYPE VARCHAR(20),
ALTER COLUMN phone2 TYPE VARCHAR(20);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE suppliers
ALTER COLUMN phone1 TYPE VARCHAR(20) CHECK (phone1 ~ '^\+?[0-9]{10,15}$'),
ALTER COLUMN phone2 TYPE VARCHAR(20) CHECK (phone2 ~ '^\+?[0-9]{10,15}$' OR phone2 IS NULL);
-- +goose StatementEnd