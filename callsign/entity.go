package callsign

import (
	"regexp"
	"strings"

	"github.com/ftl/hamradio/dxcc"
)

var basePrefixExpression = regexp.MustCompile(`^[0-9]?[A-Z]+`)

func Entity(callsign Callsign) ([]dxcc.Prefix, bool) {
	parser, err := defaultParser()
	if err != nil {
		return nil, false
	}
	return parser.Entity(callsign)
}

func EntityARRLCompliant(callsign Callsign) ([]dxcc.Prefix, bool) {
	parser, err := defaultParser()
	if err != nil {
		return nil, false
	}
	return parser.EntityARRLCompliant(callsign)
}

func entity(callsign Callsign, prefixes PrefixDatabase, onlyARRLCompliant bool) ([]dxcc.Prefix, bool) {
	find := prefixes.Find
	if onlyARRLCompliant {
		find = prefixes.FindARRLCompliant
	}

	if matches, ok := lookupExactMatch(strings.ToUpper(callsign.String()), prefixes, onlyARRLCompliant); ok {
		return matches, true
	}
	if isLocation(lookupClass(callsign.Prefix, prefixes)) {
		return find(callsign.Prefix)
	}
	if isLocation(lookupClass(callsign.Suffix, prefixes)) {
		return find(callsign.Suffix)
	}
	if key, ok := callAreaKey(callsign, prefixes); ok {
		return find(key)
	}
	return find(callsign.BaseCall)
}

func lookupExactMatch(s string, prefixes PrefixDatabase, onlyARRLCompliant bool) ([]dxcc.Prefix, bool) {
	class, matches := prefixes.Lookup(s)
	if class != dxcc.ExactMatch {
		return nil, false
	}
	if onlyARRLCompliant {
		matches = arrlCompliantPrefixes(matches)
	}
	return matches, len(matches) > 0
}

func arrlCompliantPrefixes(prefixes []dxcc.Prefix) []dxcc.Prefix {
	var result []dxcc.Prefix
	for _, prefix := range prefixes {
		if !prefix.NotARRLCompliant {
			result = append(result, prefix)
		}
	}
	return result
}

func lookupClass(part string, prefixes PrefixDatabase) dxcc.MatchClass {
	if part == "" {
		return dxcc.NoMatch
	}
	class, _ := prefixes.Lookup(part)
	return class
}

func callAreaKey(callsign Callsign, prefixes PrefixDatabase) (string, bool) {
	if callsign.CallArea == "" {
		return "", false
	}
	key := basePrefixExpression.FindString(callsign.BaseCall) + callsign.CallArea
	return key, lookupClass(key, prefixes) == dxcc.PrefixMatch
}
