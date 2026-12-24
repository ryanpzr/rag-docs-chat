package shared

const insertDocument = `
INSERT INTO documents (filename, content, size_bytes)
VALUES ($1, $2, $3)
RETURNING id, created_at`

const listSummaries = `
SELECT d.id, d.filename, d.size_bytes, COUNT(c.id)::int AS chunk_count, d.created_at
FROM documents d
LEFT JOIN chunks c ON c.document_id = d.id
GROUP BY d.id
ORDER BY d.created_at DESC, d.id DESC`

// For a vector column, atttypmod holds the declared dimension.
const embeddingDimensions = `
SELECT atttypmod
FROM pg_attribute
WHERE attrelid = 'chunks'::regclass AND attname = 'embedding'`

// Unfiltered searches use the HNSW index. By default such a scan returns at
// most hnsw.ef_search (40) rows, fewer than the candidate pool of a capped
// search; iterative scans (pgvector 0.8+) keep reading the index, up to
// hnsw.max_scan_tuples (20000). relaxed_order may return rows slightly out of
// order, so the outer queries sort again.
const enableIterativeScan = `SET LOCAL hnsw.iterative_scan = relaxed_order`

// nearestChunks is completed by one of the selects below. The first %s is an
// optional WHERE clause and the second one the ORDER BY expression.
const nearestChunks = `
WITH nearest AS MATERIALIZED (
    SELECT id, document_id, chunk_index, content, embedding <=> $1 AS distance
    FROM chunks
    %s
    ORDER BY %s
    LIMIT $2
)`

// The ORDER BY of nearestChunks. Only the bare distance operator can use the
// HNSW index. "+ 0" hides it, so the rows matched by a filter are all ranked
// exactly: an index scan filters after the fact and can give up before
// reaching the requested documents, returning too few results or none.
const (
	orderByIndex = `distance`
	orderByExact = `(embedding <=> $1) + 0`
)

// "+ 0" forces Postgres 17+ to sort again instead of trusting the CTE order.
const selectNearest = `
SELECT n.id, n.document_id, d.filename, n.chunk_index, n.content, 1 - n.distance AS score
FROM nearest n
JOIN documents d ON d.id = n.document_id
ORDER BY n.distance + 0, n.id`

// The placeholders are the per-document cap and the number of results.
const selectNearestPerDocument = `,
ranked AS (
    SELECT *, ROW_NUMBER() OVER (PARTITION BY document_id ORDER BY distance, id) AS position
    FROM nearest
)
SELECT r.id, r.document_id, d.filename, r.chunk_index, r.content, 1 - r.distance AS score
FROM ranked r
JOIN documents d ON d.id = r.document_id
WHERE r.position <= $%d
ORDER BY r.distance + 0, r.id
LIMIT $%d`
