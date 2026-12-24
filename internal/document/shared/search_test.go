package shared

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/ryanpzr/rag-docs-chat/internal/document/domain"
)

func TestBuildSearchQuery(t *testing.T) {
	ids := []int64{1, 3}
	cases := []struct {
		name     string
		params   domain.SearchParams
		contains []string
		excludes []string
		args     []any // without the embedding
	}{
		{
			name:     "plain",
			params:   domain.SearchParams{TopK: 5},
			contains: []string{"ORDER BY distance\n", "LIMIT $2"},
			excludes: []string{"WHERE", "ROW_NUMBER", "%!"},
			args:     []any{5},
		},
		{
			name:     "document filter",
			params:   domain.SearchParams{TopK: 5, DocumentIDs: ids},
			contains: []string{"document_id = ANY($3)", "ORDER BY (embedding <=> $1) + 0"},
			excludes: []string{"ORDER BY distance\n", "ROW_NUMBER", "%!"},
			args:     []any{5, ids},
		},
		{
			name:     "per document cap",
			params:   domain.SearchParams{TopK: 5, MaxPerDocument: 2},
			contains: []string{"ROW_NUMBER", "position <= $3", "LIMIT $4"},
			excludes: []string{"ANY(", "%!"},
			args:     []any{50, 2, 5},
		},
		{
			name:     "filter and cap",
			params:   domain.SearchParams{TopK: 5, DocumentIDs: ids, MaxPerDocument: 2},
			contains: []string{"document_id = ANY($3)", "ORDER BY (embedding <=> $1) + 0", "position <= $4", "LIMIT $5"},
			excludes: []string{"%!"},
			args:     []any{50, ids, 2, 5},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			query, args := buildSearchQuery(tc.params)
			for _, s := range tc.contains {
				assert.Contains(t, query, s)
			}
			for _, s := range tc.excludes {
				assert.NotContains(t, query, s)
			}
			assert.Equal(t, tc.args, args[1:])
		})
	}
}

func TestCandidatePool(t *testing.T) {
	assert.Equal(t, 10, candidatePool(1))
	assert.Equal(t, 200, candidatePool(20))
	assert.Equal(t, 200, candidatePool(50))
	assert.Equal(t, 500, candidatePool(500), "never smaller than topK")
}
