-- Миграция: создание таблицы заказов в схеме yogood_tst
CREATE TABLE yogood_tst.orders (
    id BIGSERIAL PRIMARY KEY,
    chat_id BIGINT NOT NULL,
    text TEXT NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'pending',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Индексы для производительности
CREATE INDEX idx_orders_chat_id ON yogood_tst.orders(chat_id);
CREATE INDEX idx_orders_status ON yogood_tst.orders(status);
CREATE INDEX idx_orders_created_at ON yogood_tst.orders(created_at DESC);

-- Комментарии к таблице и колонкам
COMMENT ON TABLE yogood_tst.orders IS 'Таблица заказов от пользователей Telegram бота';
COMMENT ON COLUMN yogood_tst.orders.id IS 'Уникальный идентификатор заказа';
COMMENT ON COLUMN yogood_tst.orders.chat_id IS 'ID чата Telegram пользователя';
COMMENT ON COLUMN yogood_tst.orders.text IS 'Текст заказа';
COMMENT ON COLUMN yogood_tst.orders.status IS 'Статус заказа: pending, confirmed, completed';