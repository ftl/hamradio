package callsign

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ftl/hamradio/dxcc"
)

func TestMain(m *testing.M) {
	prefixes, err := dxcc.EmbeddedPrefixes()
	if err != nil {
		panic(err)
	}
	SetDefaultPrefixes(prefixes)
	os.Exit(m.Run())
}

func TestSetDefaultPrefixes(t *testing.T) {
	original, err := getDefaultPrefixes()
	require.NoError(t, err)
	defer SetDefaultPrefixes(original)

	prefixes := dxcc.NewPrefixes()
	SetDefaultPrefixes(prefixes)

	actual, err := getDefaultPrefixes()
	require.NoError(t, err)
	assert.Same(t, prefixes, actual)
}

func TestGetDefaultPrefixes_LoadsLazily(t *testing.T) {
	original, err := getDefaultPrefixes()
	require.NoError(t, err)
	defer SetDefaultPrefixes(original)

	SetDefaultPrefixes(nil)

	actual, err := getDefaultPrefixes()
	require.NoError(t, err)
	assert.NotNil(t, actual)
}
