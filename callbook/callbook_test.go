package callbook

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ftl/hamradio/callsign"
	"github.com/ftl/hamradio/dxcc"
)

func newTestParser(t *testing.T) CallsignParser {
	t.Helper()
	prefixes, err := dxcc.EmbeddedPrefixes()
	require.NoError(t, err)
	return callsign.NewParser(prefixes)
}

type failingParser struct{}

func (failingParser) Parse(string) (callsign.Callsign, error) {
	return callsign.Callsign{}, errors.New("failing parser")
}

func TestConversionsUseTheCallsignParser(t *testing.T) {
	parser := newTestParser(t)

	info, err := qrzCallsignToInfo(&qrzCallsign{Callsign: "DL1ABC"}, parser)
	require.NoError(t, err)
	assert.Equal(t, "DL1ABC", info.Callsign.String())
	_, err = qrzCallsignToInfo(&qrzCallsign{Callsign: "DL1ABC"}, failingParser{})
	assert.Error(t, err)

	info, err = hamqthSearchToInfo(&hamqthSearch{Callsign: "DL1ABC"}, parser)
	require.NoError(t, err)
	assert.Equal(t, "DL1ABC", info.Callsign.String())
	_, err = hamqthSearchToInfo(&hamqthSearch{Callsign: "DL1ABC"}, failingParser{})
	assert.Error(t, err)
}
