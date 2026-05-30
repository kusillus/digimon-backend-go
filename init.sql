CREATE TABLE IF NOT EXISTS digimons (
    id INTEGER PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    release_date VARCHAR(255),
    levels JSONB,
    images JSONB,
    types JSONB,
    attributes JSONB,
    descriptions JSONB
);