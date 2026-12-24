package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/rag-docs-chat/internal/config"
)

func TestLoad_SearchLimits(t *testing.T) {
	cases := []struct {
		name             string
		def, max         string
		wantDef, wantMax int
		wantErr          bool
	}{
		{name: "defaults", wantDef: 5, wantMax: 20},
		{name: "custom", def: "10", max: "10", wantDef: 10, wantMax: 10},
		{name: "default zero", def: "0", wantErr: true},
		{name: "default above max", def: "21", wantErr: true},
		{name: "not a number", max: "many", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// An empty value means "use the default".
			t.Setenv("SEARCH_DEFAULT_TOP_K", tc.def)
			t.Setenv("SEARCH_MAX_TOP_K", tc.max)

			cfg, err := config.Load()

			if tc.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantDef, cfg.SearchDefaultTopK)
			assert.Equal(t, tc.wantMax, cfg.SearchMaxTopK)
		})
	}
}
