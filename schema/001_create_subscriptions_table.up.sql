-- Создание таблицы подписок
CREATE TABLE IF NOT EXISTS subscriptions (
    id SERIAL PRIMARY KEY,                                          -- Уникальный идентификатор подписки
    service_name VARCHAR(255) NOT NULL,                             -- Название сервиса подписки
    price INTEGER NOT NULL CHECK (price > 0),                      -- Стоимость месячной подписки в рублях (целое число)
    user_id UUID NOT NULL,                                          -- ID пользователя в формате UUID
    start_date VARCHAR(7) NOT NULL,                                 -- Дата начала подписки в формате MM-YYYY
    end_date VARCHAR(7),                                            -- Дата окончания подписки (опционально)
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),             -- Время создания записи
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()              -- Время последнего обновления
);

-- Создание индексов для улучшения производительности запросов
CREATE INDEX IF NOT EXISTS idx_subscriptions_user_id ON subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_subscriptions_service_name ON subscriptions(service_name);
CREATE INDEX IF NOT EXISTS idx_subscriptions_start_date ON subscriptions(start_date);
CREATE INDEX IF NOT EXISTS idx_subscriptions_end_date ON subscriptions(end_date);
CREATE INDEX IF NOT EXISTS idx_subscriptions_created_at ON subscriptions(created_at);

-- Добавляем комментарии к таблице и столбцам
COMMENT ON TABLE subscriptions IS 'Таблица для хранения информации о подписках пользователей';
COMMENT ON COLUMN subscriptions.id IS 'Уникальный идентификатор подписки';
COMMENT ON COLUMN subscriptions.service_name IS 'Название сервиса, предоставляющего подписку';
COMMENT ON COLUMN subscriptions.price IS 'Стоимость месячной подписки в рублях (только целые числа)';
COMMENT ON COLUMN subscriptions.user_id IS 'Уникальный идентификатор пользователя в формате UUID';
COMMENT ON COLUMN subscriptions.start_date IS 'Дата начала действия подписки в формате MM-YYYY';
COMMENT ON COLUMN subscriptions.end_date IS 'Дата окончания действия подписки в формате MM-YYYY (может быть NULL)';
COMMENT ON COLUMN subscriptions.created_at IS 'Временная метка создания записи';
COMMENT ON COLUMN subscriptions.updated_at IS 'Временная метка последнего обновления записи';
