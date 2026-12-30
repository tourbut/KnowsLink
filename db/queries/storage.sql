-- name: CreateOwnerKey :exec
INSERT INTO owner_keys (owner, sealed) VALUES ($1, $2) ON CONFLICT (owner) DO NOTHING;

-- name: LockOwnerKey :one
SELECT sealed FROM owner_keys WHERE owner = $1 FOR UPDATE;

-- name: ReadOwnerKey :one
SELECT sealed FROM owner_keys WHERE owner = $1;

-- name: ListOwnerKeys :many
SELECT owner, sealed FROM owner_keys;

-- name: ReplaceOwnerKey :execrows
UPDATE owner_keys SET sealed = sqlc.arg(sealed) WHERE owner = sqlc.arg(owner) AND sealed = sqlc.arg(old);

-- name: StorageUsage :many
SELECT 'memory'::text AS kind, COALESCE(agent, '')::text AS agent, count(*) AS items, sum(bytes)::bigint AS bytes
FROM memories WHERE owner = $1 GROUP BY memories.agent ORDER BY 2;

-- name: InsertMemory :exec
INSERT INTO memories (id, owner, agent, sealed, bytes) VALUES ($1, $2, $3, $4, $5);

-- name: MemoryBytes :one
SELECT bytes FROM memories
WHERE id = sqlc.arg(id) AND owner = sqlc.arg(owner) AND agent IS NOT DISTINCT FROM sqlc.narg(agent);

-- name: UpdateMemory :execrows
UPDATE memories SET sealed = sqlc.arg(sealed), bytes = sqlc.arg(bytes), updated = now()
WHERE id = sqlc.arg(id) AND owner = sqlc.arg(owner);

-- name: DeleteMemory :execrows
DELETE FROM memories
WHERE id = sqlc.arg(id) AND owner = sqlc.arg(owner) AND agent IS NOT DISTINCT FROM sqlc.narg(agent);

-- name: ClearAgentMemories :execrows
DELETE FROM memories WHERE owner = sqlc.arg(owner) AND agent = sqlc.arg(agent)::text;

-- name: ListMemories :many
SELECT id, sealed, created, updated FROM memories
WHERE owner = sqlc.arg(owner) AND agent IS NOT DISTINCT FROM sqlc.narg(agent)
  AND (sqlc.arg(before)::text = '' OR id < sqlc.arg(before)::text)
ORDER BY id DESC LIMIT sqlc.arg(page)::bigint;
