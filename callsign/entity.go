package callsign

import (
	"regexp"
	"strings"

	"github.com/ftl/hamradio/dxcc"
)

var basePrefixExpression = regexp.MustCompile(`^[0-9]?[A-Z]+`)

func Entity(callsign Callsign) ([]dxcc.Prefix, bool) {
	prefixes, err := getDefaultPrefixes()
	if err != nil {
		return nil, false
	}
	return entity(callsign, prefixes)
}

func entity(callsign Callsign, prefixes *dxcc.Prefixes) ([]dxcc.Prefix, bool) {
	if matches, ok := lookupExactMatch(strings.ToUpper(callsign.String()), prefixes); ok {
		return matches, true
	}
	if matches, ok := lookupLocation(callsign.Prefix, prefixes); ok {
		return matches, true
	}
	if matches, ok := lookupLocation(callsign.Suffix, prefixes); ok {
		return matches, true
	}
	if matches, ok := lookupCallArea(callsign, prefixes); ok {
		return matches, true
	}
	return prefixes.Find(callsign.BaseCall)
}

func lookupExactMatch(s string, prefixes *dxcc.Prefixes) ([]dxcc.Prefix, bool) {
	class, matches := prefixes.Lookup(s)
	return matches, class == dxcc.ExactMatch
}

func lookupLocation(part string, prefixes *dxcc.Prefixes) ([]dxcc.Prefix, bool) {
	if part == "" {
		return nil, false
	}
	class, matches := prefixes.Lookup(part)
	return matches, isLocation(class)
}

func lookupCallArea(callsign Callsign, prefixes *dxcc.Prefixes) ([]dxcc.Prefix, bool) {
	if callsign.CallArea == "" {
		return nil, false
	}
	key := basePrefixExpression.FindString(callsign.BaseCall) + callsign.CallArea
	class, matches := prefixes.Lookup(key)
	return matches, class == dxcc.PrefixMatch
}
