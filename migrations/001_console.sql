-- Control database only. Forward only to preserve saved projects.
BEGIN;
SELECT pg_advisory_xact_lock(72153002);
CREATE TABLE IF NOT EXISTS project_drafts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_hash bytea NOT NULL CHECK (octet_length(owner_hash) = 32),
    request_key uuid NOT NULL,
    name text NOT NULL CHECK (char_length(btrim(name)) BETWEEN 1 AND 48),
    slug text UNIQUE NOT NULL DEFAULT ('notes-' || replace(gen_random_uuid()::text, '-', '')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (owner_hash, request_key)
);
CREATE INDEX IF NOT EXISTS drafts_owner_latest ON project_drafts (owner_hash, id DESC);
COMMIT;
