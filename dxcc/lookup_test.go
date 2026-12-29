package dxcc

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrefixes_Lookup(t *testing.T) {
	prefixes, err := EmbeddedPrefixes()
	require.NoError(t, err)

	testCases := []struct {
		part           string
		expectedClass  MatchClass
		expectedPrefix string
		expectedName   string
	}{
		{"DL", PrefixMatch, "DL", "Fed. Rep. of Germany"},
		{"W6", PrefixMatch, "W", "United States"},
		{"VE3", PrefixMatch, "VE", "Canada"},
		{"KH8", PrefixMatch, "KH8", "American Samoa"},
		{"3D2", PrefixMatch, "3D2", "Fiji"},
		{"MM", PrefixMatch, "MM", "Scotland"},
		{"vp2e", CallsignShapedPrefixMatch, "VP2E", "Anguilla"},
		{"VP2E", CallsignShapedPrefixMatch, "VP2E", "Anguilla"},
		{"BA8X", CallsignShapedPrefixMatch, "BA8X", "China"},
		{"DL1ABC", CallsignMatch, "DL", "Fed. Rep. of Germany"},
		{"KH8S", CallsignMatch, "KH8", "American Samoa"},
		{"3DA0RU", CallsignMatch, "3DA", "Kingdom of Eswatini"},
		{"LU1ZA", ExactMatch, "LU1ZA", ""},
		{"K9CS/KH8S", ExactMatch, "K9CS/KH8S", "Swains Island"},
		{"4UNR", ExactMatch, "4UNR", ""},
		{"", NoMatch, "", ""},
		{"P", NoMatch, "", ""},
		{"QRP", NoMatch, "", ""},
		{"9", NoMatch, "", ""},
		{"DL1ABCDL1ABC", NoMatch, "", ""},
		{"Q1ABC", NoMatch, "", ""},
		{"K/DL1ABC", NoMatch, "", ""},
		{"VERSION", NoMatch, "", ""},
		{"VER20261224", NoMatch, "", ""},
		{"VER2026122", PrefixMatch, "VE", "Canada"},
	}
	for _, tc := range testCases {
		t.Run(tc.part, func(t *testing.T) {
			class, matches := prefixes.Lookup(tc.part)

			assert.Equal(t, tc.expectedClass, class)
			if tc.expectedClass == NoMatch {
				assert.Empty(t, matches)
				return
			}
			require.NotEmpty(t, matches)
			assert.Equal(t, tc.expectedPrefix, matches[0].Prefix)
			if tc.expectedName != "" {
				assert.Equal(t, tc.expectedName, matches[0].Name)
			}
		})
	}
}
