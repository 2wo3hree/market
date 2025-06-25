-- +goose Up
-- +goose StatementBegin
 -- DROP TABLE order_item;
  DROP TABLE order_item;
  CREATE TABLE IF NOT EXISTS order_item(
    id bigserial PRIMARY KEY,
    order_id BIGINT NOT NULL,
    products_id BIGINT NOT NULL,
    quantity INTEGER NOT NULL, --// количество на конкретном складе
    unit_price BIGINT,
    old_uni_price BIGINT, --// если заявка на смену цены
    total_price BIGINT NOT NULL,
    discount_ratio BIGINT NOT NULL,
    status CHARACTER VARYING(255) NOT NULL,
    description TEXT,
    Idempotency_key CHARACTER VARYING(255) NOT NULL,
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    create_by INTEGER NOT NULL,
    update_at TIMESTAMP WITH TIME ZONE,
    update_by INTEGER,
    delete_at TIMESTAMP WITH TIME ZONE,
    delete_by INTEGER
    );
  --  DROP TABLE orders IF EXISTS

    CREATE TABLE IF NOT EXISTS orders(
    id bigserial PRIMARY KEY,
    request_number CHARACTER VARYING(255) NOT NULL, -- или uuid
    parent_id BIGINT, --// в случае отмены заявки
    store_id BIGINT,
    warehouse_id BIGINT,
    suppliers_id BIGINT,
    quantity INTEGER NOT NULL, --// количество позиций товара в заявке
    total_amount BIGINT NOT NULL, --// общая стоимость
    status CHARACTER VARYING(255) NOT NULL,
    description TEXT,
    create_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    create_by INTEGER NOT NULL,
    update_at TIMESTAMP WITH TIME ZONE,
    update_by INTEGER,
    delete_at TIMESTAMP WITH TIME ZONE,
    delete_by INTEGER
    );


CREATE OR REPLACE VIEW v_orders_with_total AS
SELECT 
    o.id,
    o.request_number,
    o.parent_id,
    o.store_id,
    o.warehouse_id,
    o.suppliers_id,
    o.status,
    o.description,
    o.create_at,
    o.create_by,
    o.update_at,
    o.update_by,
    o.delete_at,
    o.delete_by,
    COALESCE(SUM(oi.total_price), 0) AS total_amount,
    COALESCE(SUM(oi.quantity), 0) AS quantity
FROM orders o
LEFT JOIN order_item oi ON oi.order_id = o.id AND oi.delete_at IS NULL
GROUP BY o.id;


-- +goose StatementEnd
  
-- +goose Down
-- +goose StatementBegin
    DROP TABLE order_item;
    DROP TABLE orders;

-- +goose StatementEnd
