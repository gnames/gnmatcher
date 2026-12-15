package matcher

import (
	"testing"

	vlib "github.com/gnames/gnlib/ent/verifier"
	"github.com/gnames/gnparser"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDetectAbbreviated(t *testing.T) {
	parser := gnparser.New(gnparser.NewConfig())

	tests := []struct {
		msg, name string
		abbr      bool
	}{
		{"binomial", "E. arvense", true},
		{"trinomial", "E. arvense var. alpestre", true},
		{"full name", "Equisetum arvense", false},
		{"incomplete formula", "Equisetum arvense × fluviatile", false},
		// The parser expands "E." to the genus given before it.
		{"expanded formula", "Equisetum arvense × E. fluviatile", false},
		{"expanded with authors", "Equisetum arvense L. × E. fluviatile L.", false},
		// Nothing to expand "E." with, the canonical form keeps it.
		{"first parent", "E. arvense × Equisetum fluviatile", true},
		{"both parents", "E. arvense × E. fluviatile", true},
		{"genus parent", "Equisetum × E. fluviatile", true},
	}

	for _, tt := range tests {
		t.Run(tt.msg, func(t *testing.T) {
			prsd := parser.ParseName(tt.name)
			require.True(t, prsd.Parsed)
			res := detectAbbreviated(&prsd)
			if !tt.abbr {
				assert.Nil(t, res)
				return
			}
			require.NotNil(t, res)
			assert.Equal(t, vlib.NoMatch, res.MatchType)
			assert.Equal(t, tt.name, res.Name)
			assert.Equal(t, prsd.VerbatimID, res.ID)
		})
	}
}
