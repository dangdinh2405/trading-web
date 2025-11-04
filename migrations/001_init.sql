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
