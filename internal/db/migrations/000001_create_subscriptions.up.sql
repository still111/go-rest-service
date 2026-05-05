CREATE TABLE subscriptions (
    id UUID PRIMARY KEY,
    service_name TEXT NOT NULL,
    monthly_price_rubles BIGINT NOT NULL,
    user_id UUID NOT NULL,
    start_year INT NOT NULL,
    start_month SMALLINT NOT NULL CHECK (start_month >= 1 AND start_month <= 12),
    end_year INT,
    end_month SMALLINT CHECK (end_month IS NULL OR (end_month >= 1 AND end_month <= 12)),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT subscriptions_end_pair CHECK (
        (end_year IS NULL AND end_month IS NULL)
        OR (end_year IS NOT NULL AND end_month IS NOT NULL)
    )
);

CREATE INDEX idx_subscriptions_user_id ON subscriptions (user_id);
