-- Create payment_methods table
CREATE TABLE IF NOT EXISTS payment_methods (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    type VARCHAR(100) NOT NULL, -- card, cash, transfer, etc.
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    created_by BIGINT NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE,
    updated_by BIGINT,
    deleted_at TIMESTAMP WITH TIME ZONE,
    deleted_by BIGINT
);

-- Create indexes
CREATE INDEX idx_payment_methods_name ON payment_methods(name);
CREATE INDEX idx_payment_methods_type ON payment_methods(type);
CREATE INDEX idx_payment_methods_is_active ON payment_methods(is_active);
CREATE INDEX idx_payment_methods_created_at ON payment_methods(created_at);
CREATE INDEX idx_payment_methods_deleted_at ON payment_methods(deleted_at);

-- Insert default payment methods
INSERT INTO payment_methods (name, type, description, created_by) VALUES
('Банковская карта', 'card', 'Оплата банковской картой (Visa, MasterCard, МИР)', 1),
('Наличные', 'cash', 'Оплата наличными при получении', 1),
('Банковский перевод', 'transfer', 'Перевод на расчетный счет', 1),
('Электронные деньги', 'ewallet', 'Оплата через электронные кошельки (Qiwi, WebMoney, ЮMoney)', 1),
('Криптовалюта', 'crypto', 'Оплата криптовалютой (Bitcoin, Ethereum)', 1);

-- Comments
COMMENT ON TABLE payment_methods IS 'Методы платежей';
COMMENT ON COLUMN payment_methods.id IS 'Уникальный идентификатор метода платежа';
COMMENT ON COLUMN payment_methods.name IS 'Название метода платежа';
COMMENT ON COLUMN payment_methods.type IS 'Тип метода платежа (card, cash, transfer, ewallet, crypto)';
COMMENT ON COLUMN payment_methods.description IS 'Описание метода платежа';
COMMENT ON COLUMN payment_methods.is_active IS 'Активен ли метод платежа';
COMMENT ON COLUMN payment_methods.created_at IS 'Дата и время создания';
COMMENT ON COLUMN payment_methods.created_by IS 'ID пользователя, создавшего запись';
COMMENT ON COLUMN payment_methods.updated_at IS 'Дата и время последнего обновления';
COMMENT ON COLUMN payment_methods.updated_by IS 'ID пользователя, обновившего запись';
COMMENT ON COLUMN payment_methods.deleted_at IS 'Дата и время мягкого удаления';
COMMENT ON COLUMN payment_methods.deleted_by IS 'ID пользователя, удалившего запись'; 