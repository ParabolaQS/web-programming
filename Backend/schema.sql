CREATE TABLE IF NOT EXISTS metadata (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS countries (
  code TEXT PRIMARY KEY CHECK (char_length(code) = 2),
  name TEXT NOT NULL,
  region TEXT NOT NULL,
  lat DOUBLE PRECISION NOT NULL DEFAULT 0,
  lng DOUBLE PRECISION NOT NULL DEFAULT 0,
  description TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS classifications (
  name TEXT PRIMARY KEY,
  description TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS breeds (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  country_code TEXT NOT NULL REFERENCES countries(code),
  classification TEXT NOT NULL REFERENCES classifications(name),
  size TEXT NOT NULL,
  coat TEXT NOT NULL,
  lifespan_min INTEGER NOT NULL CHECK (lifespan_min > 0),
  lifespan_max INTEGER NOT NULL CHECK (lifespan_max >= lifespan_min),
  weight_min DOUBLE PRECISION NOT NULL CHECK (weight_min > 0),
  weight_max DOUBLE PRECISION NOT NULL CHECK (weight_max >= weight_min),
  energy INTEGER NOT NULL CHECK (energy BETWEEN 1 AND 5),
  affection INTEGER NOT NULL CHECK (affection BETWEEN 1 AND 5),
  grooming INTEGER NOT NULL CHECK (grooming BETWEEN 1 AND 5),
  summary TEXT NOT NULL,
  history TEXT NOT NULL,
  care TEXT NOT NULL,
  health TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS breed_tags (
  breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
  kind TEXT NOT NULL CHECK (kind IN ('color', 'temperament', 'recognition', 'source')),
  label TEXT NOT NULL,
  PRIMARY KEY (breed_id, kind, label)
);

CREATE TABLE IF NOT EXISTS images (
  id BIGSERIAL PRIMARY KEY,
  breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
  src TEXT NOT NULL,
  alt TEXT NOT NULL,
  credit TEXT NOT NULL DEFAULT '',
  url TEXT NOT NULL DEFAULT '',
  position INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin')),
  created_at BIGINT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_lower ON users (LOWER(email));

CREATE TABLE IF NOT EXISTS sessions (
  token_hash TEXT PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  expires_at BIGINT NOT NULL
);

CREATE TABLE IF NOT EXISTS favorites (
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
  PRIMARY KEY (user_id, breed_id)
);

CREATE TABLE IF NOT EXISTS history (
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
  viewed_at BIGINT NOT NULL,
  PRIMARY KEY (user_id, breed_id)
);

CREATE TABLE IF NOT EXISTS collections (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  UNIQUE (user_id, name)
);

CREATE TABLE IF NOT EXISTS collection_breeds (
  collection_id BIGINT NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
  breed_id TEXT NOT NULL REFERENCES breeds(id) ON DELETE CASCADE,
  PRIMARY KEY (collection_id, breed_id)
);

CREATE TABLE IF NOT EXISTS quiz_scores (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  score INTEGER NOT NULL,
  total INTEGER NOT NULL,
  created_at BIGINT NOT NULL
);

CREATE INDEX IF NOT EXISTS breeds_country ON breeds(country_code);
CREATE INDEX IF NOT EXISTS sessions_expiry ON sessions(expires_at);
CREATE INDEX IF NOT EXISTS history_recent ON history(user_id, viewed_at DESC);
