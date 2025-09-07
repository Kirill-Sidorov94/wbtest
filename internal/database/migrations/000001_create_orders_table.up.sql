CREATE TABLE IF NOT EXISTS orders (
    order_uid VARCHAR(64) NOT NULL PRIMARY KEY,
    track_number TEXT DEFAULT '',
    entry TEXT DEFAULT '',
    delivery JSONB NOT NULL DEFAULT '{}'::jsonb,
    payment JSONB NOT NULL DEFAULT '{}'::jsonb,
    items JSONB NOT NULL DEFAULT '[]'::jsonb,
    locale TEXT DEFAULT '',
    internal_signature TEXT DEFAULT '',
    customer_id TEXT DEFAULT '',
    delivery_service TEXT DEFAULT '',
    shardkey TEXT DEFAULT '',
    sm_id INTEGER DEFAULT 0,
    date_created TIMESTAMP WITH TIME ZONE NOT NULL,
    oof_shard TEXT DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_orders_date_created ON orders USING btree (date_created);