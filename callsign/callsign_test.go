package callsign

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ftl/hamradio/dxcc"
)

func newTestParser(t *testing.T) *Parser {
	t.Helper()
	prefixes, err := dxcc.EmbeddedPrefixes()
	require.NoError(t, err)
	return NewParser(prefixes)
}

func TestDefaultParser(t *testing.T) {
	call, err := Parse("DL1ABC/P")
	require.NoError(t, err)
	assert.Equal(t, Callsign{BaseCall: "DL1ABC", WorkingCondition: "P"}, call)
	assert.Equal(t, call, MustParse("DL1ABC/P"))

	assert.Equal(t, []Callsign{call}, FindAll("CQ DE DL1ABC/P"))

	entities, found := Entity(call)
	require.True(t, found)
	assert.Equal(t, "Fed. Rep. of Germany", entities[0].Name)

	entities, found = EntityARRLCompliant(call)
	require.True(t, found)
	assert.Equal(t, "Fed. Rep. of Germany", entities[0].Name)
}

func TestParse(t *testing.T) {
	parser := newTestParser(t)

	testCases := []struct {
		callsign string
		expected Callsign
		valid    bool
	}{
		{"K/DL1ABC/9/P", Callsign{Prefix: "K", BaseCall: "DL1ABC", CallArea: "9", WorkingCondition: "P"}, true},
		{"DL1ABC/9/P", Callsign{Prefix: "", BaseCall: "DL1ABC", CallArea: "9", WorkingCondition: "P"}, true},
		{"DL1ABC/9", Callsign{Prefix: "", BaseCall: "DL1ABC", CallArea: "9", WorkingCondition: ""}, true},
		{"DL1ABC/P", Callsign{Prefix: "", BaseCall: "DL1ABC", Suffix: "", WorkingCondition: "P"}, true},
		{"K/DL1ABC/P", Callsign{Prefix: "K", BaseCall: "DL1ABC", Suffix: "", WorkingCondition: "P"}, true},
		{"K/DL1ABC", Callsign{Prefix: "K", BaseCall: "DL1ABC", Suffix: "", WorkingCondition: ""}, true},
		{"K/DL1ABC/9", Callsign{Prefix: "K", BaseCall: "DL1ABC", CallArea: "9", WorkingCondition: ""}, true},
		{"DL1ABC", Callsign{Prefix: "", BaseCall: "DL1ABC", Suffix: "", WorkingCondition: ""}, true},
		{"3DA0RU", Callsign{Prefix: "", BaseCall: "3DA0RU", Suffix: "", WorkingCondition: ""}, true},
		{" dl1abc/p ", Callsign{BaseCall: "DL1ABC", WorkingCondition: "P"}, true},
		{"", Callsign{}, false},
		{"DLABC", Callsign{}, false},
		{"DL1ABCDL1ABC", Callsign{}, false},
		// TN (Congo) is a valid prefix. Parse does not check if the letter run before the digit is plausible.
		// CW artifacts like TNX5NN must be filtered by the application.
		{"TNX5NN", Callsign{BaseCall: "TNX5NN"}, true},
		// OEM is a valid Austrian special prefix. cty.dat does not list it, but OE matches.
		{"OEM3SGU", Callsign{BaseCall: "OEM3SGU"}, true},

		{"W6/DL1ABC", Callsign{Prefix: "W6", BaseCall: "DL1ABC"}, true},
		{"DL1ABC/KH6", Callsign{BaseCall: "DL1ABC", Suffix: "KH6"}, true},
		{"VP2E/K1ABC", Callsign{Prefix: "VP2E", BaseCall: "K1ABC"}, true},
		{"W1AW/VP2E", Callsign{BaseCall: "W1AW", Suffix: "VP2E"}, true},
		{"VP2E", Callsign{BaseCall: "VP2E"}, true},
		{"BA8X", Callsign{BaseCall: "BA8X"}, true},
		{"4UNR", Callsign{BaseCall: "4UNR"}, true},
		{"LU1ZA/P", Callsign{BaseCall: "LU1ZA", WorkingCondition: "P"}, true},
		{"KH6/LU1ZA", Callsign{Prefix: "KH6", BaseCall: "LU1ZA"}, true},
		{"KC4/KL5SE", Callsign{Prefix: "KC4", BaseCall: "KL5SE"}, true},
		{"EA6SX/8", Callsign{BaseCall: "EA6SX", CallArea: "8"}, true},
		{"K9CS/KH8S", Callsign{BaseCall: "K9CS", Suffix: "KH8S"}, true},
		{"W1AW/7AZ", Callsign{BaseCall: "W1AW", Suffix: "7AZ"}, true},
		{"LU1ALF/D", Callsign{BaseCall: "LU1ALF", Suffix: "D"}, true},
		{"K1ABC/MM", Callsign{BaseCall: "K1ABC", WorkingCondition: "MM"}, true},
		{"MM/K1ABC", Callsign{Prefix: "MM", BaseCall: "K1ABC"}, true},
		{"K1ABC/B", Callsign{BaseCall: "K1ABC", WorkingCondition: "B"}, true},
		{"K1ABC/QRP", Callsign{BaseCall: "K1ABC", WorkingCondition: "QRP"}, true},
		{"K1ABC/LH", Callsign{BaseCall: "K1ABC", WorkingCondition: "LH"}, true},

		{"LU9XYZ/D", Callsign{}, false},
		{"K1ABC/QQ", Callsign{}, false},
		{"Q1ABC", Callsign{}, false},
		{"P", Callsign{}, false},
		{"9/K1ABC", Callsign{}, false},
		{"DL1ABC/22", Callsign{}, false},
		{"DL1ABC/OE2XYZ", Callsign{}, false},
		{"VP2E/BA8X", Callsign{}, false},
		{"DL1ABC/P/M", Callsign{}, false},
		{"K1ABC/KH6/2", Callsign{}, false},
		{"K/DL1ABC/KH6", Callsign{}, false},
		{"K/DL1ABC/KH6/9/P", Callsign{}, false},
		{"DL1ABC//P", Callsign{}, false},
		{"DL1 ABC", Callsign{}, false},
	}

	for _, testCase := range testCases {
		t.Run(testCase.callsign, func(t *testing.T) {
			actual, err := parser.Parse(testCase.callsign)
			if testCase.valid {
				require.NoError(t, err)
				assert.Equal(t, testCase.expected, actual)
			} else {
				assert.Error(t, err)
			}
		})
	}
}

func TestCallsignToString(t *testing.T) {
	testCases := []struct {
		callsign Callsign
		expected string
	}{
		{Callsign{Prefix: "PRE", BaseCall: "BASE", Suffix: "SUF", WorkingCondition: "WC"}, "PRE/BASE/SUF/wc"},
		{Callsign{Prefix: "", BaseCall: "BASE", Suffix: "SUF", WorkingCondition: "WC"}, "BASE/SUF/wc"},
		{Callsign{Prefix: "", BaseCall: "BASE", Suffix: "SUF", WorkingCondition: ""}, "BASE/SUF"},
		{Callsign{Prefix: "", BaseCall: "BASE", Suffix: "", WorkingCondition: "WC"}, "BASE/wc"},
		{Callsign{Prefix: "PRE", BaseCall: "BASE", Suffix: "", WorkingCondition: "WC"}, "PRE/BASE/wc"},
		{Callsign{Prefix: "PRE", BaseCall: "BASE", Suffix: "", WorkingCondition: ""}, "PRE/BASE"},
		{Callsign{Prefix: "PRE", BaseCall: "BASE", Suffix: "SUF", WorkingCondition: ""}, "PRE/BASE/SUF"},
		{Callsign{Prefix: "", BaseCall: "BASE", Suffix: "", WorkingCondition: ""}, "BASE"},
		{Callsign{Prefix: "PRE", BaseCall: "BASE", CallArea: "9", WorkingCondition: "WC"}, "PRE/BASE/9/wc"},
		{Callsign{Prefix: "", BaseCall: "BASE", CallArea: "9", WorkingCondition: ""}, "BASE/9"},
	}

	for _, testCase := range testCases {
		s := testCase.callsign.String()
		if s != testCase.expected {
			t.Errorf("expected %q, but got %q", testCase.expected, s)
		}
	}
}

func TestFindAll(t *testing.T) {
	parser := newTestParser(t)

	testCases := []struct {
		s     string
		count int
	}{
		{"", 0},
		{"DL1ABC", 1},
		{"DL1ABCDL1ABC", 0},
		{"DL1ABC DL1ABC", 2},
		{"DL1ABC,K1ABC", 2},
		{"cq de dl1abc/p k", 1},
		{"TNX 5NN DL1ABC", 1},
	}

	for _, testCase := range testCases {
		found := parser.FindAll(testCase.s)
		if len(found) != testCase.count {
			t.Errorf("expected %d, but got %v", testCase.count, found)
		}
	}
}

func TestFindAll_KeepsAllParts(t *testing.T) {
	parser := newTestParser(t)

	found := parser.FindAll("QRV W6/DL1ABC AND N8BJQ/KH9")

	assert.Equal(t, []Callsign{
		{Prefix: "W6", BaseCall: "DL1ABC"},
		{BaseCall: "N8BJQ", Suffix: "KH9"},
	}, found)
}

type emptyPrefixDatabase struct{}

func (emptyPrefixDatabase) Lookup(string) (dxcc.MatchClass, []dxcc.Prefix) { return dxcc.NoMatch, nil }
func (emptyPrefixDatabase) Find(string) ([]dxcc.Prefix, bool)              { return nil, false }
func (emptyPrefixDatabase) FindARRLCompliant(string) ([]dxcc.Prefix, bool) { return nil, false }

func TestParser_UsesTheGivenPrefixDatabase(t *testing.T) {
	parser := NewParser(emptyPrefixDatabase{})

	_, err := parser.Parse("DL1ABC")
	assert.Error(t, err)

	_, found := parser.Entity(Callsign{BaseCall: "DL1ABC"})
	assert.False(t, found)
}
