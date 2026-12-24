package shared

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/pgvector/pgvector-go"

	"github.com/ryanpzr/rag-docs-chat/internal/document/domain"
)

// With a per-document cap, the nearest candidatesPerResult*TopK chunks are
// read from the index (at most maxCandidates) before the cap is applied.
const (
	candidatesPerResult = 10
	maxCandidates       = 200
)

// SearchSimilar returns the chunks closest to params.Embedding by cosine
// distance, closest first.
//
// Without DocumentIDs the search is approximate (HNSW index). With them it is
// an exact scan of those documents.
//
// With MaxPerDocument set, the result is approximate: the cap is applied to a
// limited pool of nearest candidates, so one very dominant document can leave
// fewer than TopK results. Ranking the whole table per document would be exact,
// but could not use the HNSW index.
func (r *repository) SearchSimilar(ctx context.Context, params domain.SearchParams) ([]domain.ScoredChunk, error) {
	query, args := buildSearchQuery(params)

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	if _, err := tx.Exec(ctx, enableIterativeScan); err != nil {
		return nil, fmt.Errorf("enable iterative index scan: %w", err)
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search chunks: %w", err)
	}
	chunks, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.ScoredChunk, error) {
		var c domain.ScoredChunk
		err := row.Scan(&c.ChunkID, &c.DocumentID, &c.Filename, &c.ChunkIndex, &c.Content, &c.Score)
		return c, err
	})
	if err != nil {
		return nil, fmt.Errorf("scan chunks: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return chunks, nil
}

// buildSearchQuery picks the SQL and arguments that match params.
func buildSearchQuery(params domain.SearchParams) (string, []any) {
	limit := params.TopK
	if params.MaxPerDocument > 0 {
		limit = candidatePool(params.TopK)
	}
	args := []any{pgvector.NewVector(params.Embedding), limit}

	filter, orderBy := "", orderByIndex
	if len(params.DocumentIDs) > 0 {
		args = append(args, params.DocumentIDs)
		filter = fmt.Sprintf("WHERE document_id = ANY($%d)", len(args))
		orderBy = orderByExact
	}

	query := fmt.Sprintf(nearestChunks, filter, orderBy)
	if params.MaxPerDocument == 0 {
		return query + selectNearest, args
	}
	args = append(args, params.MaxPerDocument, params.TopK)
	return query + fmt.Sprintf(selectNearestPerDocument, len(args)-1, len(args)), args
}

// candidatePool is the number of chunks to rank when capping per document.
// It is never smaller than topK.
func candidatePool(topK int) int {
	return max(topK, min(topK*candidatesPerResult, maxCandidates))
}
