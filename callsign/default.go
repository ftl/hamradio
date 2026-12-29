package callsign

import (
	"sync"

	"github.com/ftl/hamradio/dxcc"
)

var (
	defaultPrefixesLock sync.Mutex
	defaultPrefixes     *dxcc.Prefixes
)

func SetDefaultPrefixes(prefixes *dxcc.Prefixes) {
	defaultPrefixesLock.Lock()
	defer defaultPrefixesLock.Unlock()
	defaultPrefixes = prefixes
}

func getDefaultPrefixes() (*dxcc.Prefixes, error) {
	defaultPrefixesLock.Lock()
	defer defaultPrefixesLock.Unlock()
	if defaultPrefixes != nil {
		return defaultPrefixes, nil
	}

	prefixes, _, err := dxcc.DefaultPrefixes(false)
	if err != nil {
		return nil, err
	}
	defaultPrefixes = prefixes
	return defaultPrefixes, nil
}
