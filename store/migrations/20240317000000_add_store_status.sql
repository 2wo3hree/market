-- +goose Up
-- SQL in this section is executed when the migration is applied

-- Создаем тип ENUM для статуса
CREATE TYPE store_status AS ENUM ('работает', 'закрыт', 'не_принимает', 'карантин');

-- Добавляем колонку status с типом ENUM
ALTER TABLE stores ADD COLUMN status store_status NOT NULL DEFAULT 'работает';

-- +goose Down
-- SQL in this section is executed when the migration is rolled back

-- Удаляем колонку status
ALTER TABLE stores DROP COLUMN status;

-- Удаляем тип ENUM
DROP TYPE store_status; 