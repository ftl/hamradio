package callsign

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntity(t *testing.T) {
	parser := newTestParser(t)

	testCases := []struct {
		callsign     string
		expectedName string
	}{
		{"DL1ABC", "Fed. Rep. of Germany"},
		{"DL1ABC/P", "Fed. Rep. of Germany"},
		{"K9CS/KH8S", "Swains Island"},
		{"W1AW/7AZ", "United States"},
		{"VP2E/K1ABC", "Anguilla"},
		{"W1AW/VP2E", "Anguilla"},
		{"KH6/LU1ZA", "Hawaii"},
		{"LU1ZA", "South Orkney Islands"},
		{"LU1ZA/P", "South Orkney Islands"},
		{"UA1ABC", "European Russia"},
		{"UA1ABC/9", "Asiatic Russia"},
		{"KH6ABC/2", "Guam"},
		{"K1ABC/9", "United States"},
		{"K/DL1ABC/9", "United States"},
	}
	for _, tc := range testCases {
		t.Run(tc.callsign, func(t *testing.T) {
			entities, found := parser.Entity(parser.MustParse(tc.callsign))

			require.True(t, found)
			require.NotEmpty(t, entities)
			assert.Equal(t, tc.expectedName, entities[0].Name)
		})
	}
}

func TestEntity_NotFound(t *testing.T) {
	parser := newTestParser(t)

	_, found := parser.Entity(Callsign{BaseCall: "Q1ABC"})

	assert.False(t, found)
}

func TestEntityARRLCompliant(t *testing.T) {
	parser := newTestParser(t)

	testCases := []struct {
		callsign         string
		expectedName     string
		expectedARRLName string
	}{
		{"DL1ABC", "Fed. Rep. of Germany", "Fed. Rep. of Germany"},
		{"IT9ABC", "Sicily", "Italy"},
		{"IT9ABC/P", "Sicily", "Italy"},
		{"K1ABC/IG9", "African Italy", "Italy"},
		{"TA3ABC/1", "European Turkey", "Asiatic Turkey"},
		{"JW5MUA", "Bear Island", "Svalbard"},
		{"UA1ABC/9", "Asiatic Russia", "Asiatic Russia"},
		{"K9CS/KH8S", "Swains Island", "Swains Island"},
	}
	for _, tc := range testCases {
		t.Run(tc.callsign, func(t *testing.T) {
			call := parser.MustParse(tc.callsign)

			entities, found := parser.Entity(call)
			require.True(t, found)
			assert.Equal(t, tc.expectedName, entities[0].Name)

			arrlEntities, found := parser.EntityARRLCompliant(call)
			require.True(t, found)
			assert.Equal(t, tc.expectedARRLName, arrlEntities[0].Name)
		})
	}
}
