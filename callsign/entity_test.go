package callsign

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntity(t *testing.T) {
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
			entities, found := Entity(MustParse(tc.callsign))

			require.True(t, found)
			require.NotEmpty(t, entities)
			assert.Equal(t, tc.expectedName, entities[0].Name)
		})
	}
}

func TestEntity_NotFound(t *testing.T) {
	_, found := Entity(Callsign{BaseCall: "Q1ABC"})

	assert.False(t, found)
}
