CREATE TABLE exercises (
    id          BIGSERIAL PRIMARY KEY,
    name        TEXT NOT NULL,
    muscles     []TEXT NOT NULL,
    gif_url     TEXT NOT NULL
);