package matcher

import (
	"testing"

	mlib "github.com/gnames/gnlib/ent/matcher"
	vlib "github.com/gnames/gnlib/ent/verifier"
	"github.com/gnames/gnmatcher/pkg/config"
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

// TestMatchNamesHybridFormula checks that hybrid formulae are matched
// fuzzily, even though their cardinality is 0, and that uninomials still
// are not.
func TestMatchNamesHybridFormula(t *testing.T) {
	const (
		formula   = "Equisetum arvense × Equisetum fluviatile"
		typo      = "Equisetum arvense × Equisetum fluvatile"
		genus     = "Equisetum"
		genusTypo = "Equisetvm"
	)
	parser := gnparser.New(gnparser.NewConfig())
	stem := func(name string) string {
		return parser.ParseName(name).Canonical.Stemmed
	}
	require.NotEqual(t, stem(formula), stem(typo))

	fm := stemsMock{
		fuzzy: map[string][]string{
			stem(typo):      {stem(formula)},
			stem(genusTypo): {stem(genus)},
		},
		items: map[string][]mlib.MatchItem{
			stem(formula): {{ID: "1", MatchStr: formula}},
			stem(genus):   {{ID: "2", MatchStr: genus}},
		},
	}
	m := NewMatcher(
		exactMatcherMock{}, fm, virusMatcherMock{},
		config.Config{JobsNum: 1},
	)

	res := m.MatchNames([]string{typo, "Equisetum arvense × Aus bus", genusTypo})
	require.Len(t, res.Matches, 3)

	assert.Equal(t, vlib.Fuzzy, res.Matches[0].MatchType)
	require.Len(t, res.Matches[0].MatchItems, 1)
	assert.Equal(t, formula, res.Matches[0].MatchItems[0].MatchStr)
	assert.Equal(t, 1, res.Matches[0].MatchItems[0].EditDistance)

	// Formulae are not matched partially.
	assert.Equal(t, vlib.NoMatch, res.Matches[1].MatchType)

	// Uninomials are not matched fuzzily by default.
	assert.Equal(t, vlib.NoMatch, res.Matches[2].MatchType)
}

// stemsMock is a fuzzy matcher with stems given by a test.
type stemsMock struct {
	fuzzy map[string][]string
	items map[string][]mlib.MatchItem
}

func (stemsMock) Init() error                 { return nil }
func (stemsMock) SetConfig(cfg config.Config) {}

func (sm stemsMock) MatchStem(stem string) []string {
	return sm.fuzzy[stem]
}

func (sm stemsMock) MatchStemExact(stem string) bool {
	_, ok := sm.items[stem]
	return ok
}

func (sm stemsMock) StemToMatchItems(stem string) ([]mlib.MatchItem, error) {
	return sm.items[stem], nil
}

type virusMatcherMock struct{}

func (virusMatcherMock) Init() error                 { return nil }
func (virusMatcherMock) SetConfig(cfg config.Config) {}
func (virusMatcherMock) NameToBytes(s string) []byte { return []byte(s) }

func (virusMatcherMock) MatchVirus(s string) ([]mlib.MatchItem, error) {
	return nil, nil
}
