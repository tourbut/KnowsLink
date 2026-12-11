-- What an owner keeps on the server (SAR-MEMORY-001): sealed memories, each owner's under its own wrapped data key.
-- Deleting an owner_keys row erases that owner's stored data and the only key that opens its copies.
-- +goose Up
CREATE TABLE owner_keys (
    owner text PRIMARY KEY,
    sealed text NOT NULL
);
CREATE TABLE memories (
    id text COLLATE "C" PRIMARY KEY,
    owner text NOT NULL REFERENCES owner_keys (owner) ON DELETE CASCADE,
    agent text,
    sealed text NOT NULL,
    bytes integer NOT NULL CHECK (bytes > 0),
    created timestamptz NOT NULL DEFAULT now(),
    updated timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX memories_owner ON memories (owner, agent, id);
-- +goose Down
-- Fail closed: dropping the tables would delete what owners saved; an older relay just leaves them unread.
-- +goose StatementBegin
DO $$ BEGIN RAISE EXCEPTION 'owner storage downgrade requires reviewed recovery'; END $$;
-- +goose StatementEnd
