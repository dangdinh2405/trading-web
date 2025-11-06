CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  email TEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TYPE order_side AS ENUM ('buy','sell');
CREATE TYPE order_type AS ENUM ('market','limit');
CREATE TYPE order_status AS ENUM ('new','accepted','filled','rejected','canceled');

CREATE TABLE IF NOT EXISTS orders (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  user_id UUID REFERENCES users(id),
  symbol TEXT NOT NULL,
  side order_side NOT NULL,
  type order_type NOT NULL,
  price NUMERIC(18,6),
  qty NUMERIC(18,6) NOT NULL,
  status order_status NOT NULL DEFAULT 'new',
  created_at TIMESTAMPTZ DEFAULT now()
);

CREATE TABLE IF NOT EXISTS candles (
  symbol TEXT NOT NULL,
  interval TEXT NOT NULL DEFAULT '1d',
  open_time TIMESTAMPTZ NOT NULL,
  open_i BIGINT NOT NULL,
  high_i BIGINT NOT NULL,
  low_i BIGINT NOT NULL,
  close_i BIGINT NOT NULL,
  volume_i BIGINT NOT NULL,
  close_time TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (symbol, interval, open_time)
);

CREATE INDEX IF NOT EXISTS idx_candles_symbol_time ON candles(symbol, open_time DESC);

CREATE TABLE IF NOT EXISTS trades (
  id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  symbol TEXT NOT NULL,
  price NUMERIC(18,6) NOT NULL,
  qty NUMERIC(18,6) NOT NULL,
  buy_order_id UUID REFERENCES orders(id),
  sell_order_id UUID REFERENCES orders(id),
  created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_trades_symbol_time ON trades(symbol, created_at DESC);
