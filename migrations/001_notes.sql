-- Forward only. Dropping this table would destroy saved notes.
BEGIN;
SELECT pg_advisory_xact_lock(72153001);
CREATE TABLE IF NOT EXISTS notes (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_hash bytea NOT NULL CHECK (octet_length(owner_hash) = 32),
    body text NOT NULL CHECK (char_length(btrim(body)) BETWEEN 1 AND 500),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS notes_owner_latest ON notes (owner_hash, id DESC);
COMMIT;
