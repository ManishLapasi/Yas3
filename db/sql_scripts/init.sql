-- schema.sql
CREATE SCHEMA IF NOT EXISTS yas;

CREATE TABLE IF NOT EXISTS yas.buckets (
    name        TEXT NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS yas.files (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    bucket_name TEXT NOT NULL,
    size        BIGINT NOT NULL DEFAULT 0,
    num_chunks  INTEGER NOT NULL DEFAULT 0,
    status      TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'complete', 'failed')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (bucket_name) REFERENCES yas.buckets(name) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS yas.chunks (
    file_id     UUID NOT NULL,
    chunk_index INTEGER NOT NULL,
    store_loc   TEXT NOT NULL,
    chunk_size  BIGINT NOT NULL DEFAULT 0,
    checksum    TEXT,
    PRIMARY KEY (file_id, chunk_index),
    FOREIGN KEY (file_id) REFERENCES yas.files(id) ON DELETE CASCADE
);
