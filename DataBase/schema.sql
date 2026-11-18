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
