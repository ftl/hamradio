package callsign

import (
	"regexp"
	"strings"

	"github.com/ftl/hamradio/dxcc"
)

const maxParts = 4

var (
	partExpression     = regexp.MustCompile(`^[A-Z0-9]+$`)
	callAreaExpression = regexp.MustCompile(`^[0-9]$`)
)

var callsignWorkingConditions = map[string]bool{
	"P":   true,
	"A":   true,
	"M":   true,
	"MM":  true,
	"AM":  true,
	"QRP": true,
	"LH":  true,
	"B":   true,
}

type classifiedPart struct {
	value string
	class dxcc.MatchClass
}

func parse(s string, prefixes PrefixDatabase) (Callsign, bool) {
	parts, ok := splitParts(s)
	if !ok {
		return Callsign{}, false
	}
	parts, callArea, workingCondition := splitTrailingParts(parts)
	classifiedParts := classifyParts(parts, prefixes)

	result, ok := assignParts(classifiedParts)
	if !ok || (result.Suffix != "" && callArea != "") {
		if !isExactMatch(s, prefixes) {
			return Callsign{}, false
		}
		result = assignExactMatchParts(classifiedParts)
	}
	result.CallArea = callArea
	result.WorkingCondition = workingCondition
	return result, true
}

func splitParts(s string) ([]string, bool) {
	parts := strings.Split(s, "/")
	if len(parts) > maxParts {
		return nil, false
	}
	for _, part := range parts {
		if !partExpression.MatchString(part) {
			return nil, false
		}
	}
	return parts, true
}

func splitTrailingParts(parts []string) (rest []string, callArea string, workingCondition string) {
	rest = parts
	if len(rest) > 1 && callsignWorkingConditions[rest[len(rest)-1]] {
		workingCondition = rest[len(rest)-1]
		rest = rest[:len(rest)-1]
	}
	if len(rest) > 1 && callAreaExpression.MatchString(rest[len(rest)-1]) {
		callArea = rest[len(rest)-1]
		rest = rest[:len(rest)-1]
	}
	return rest, callArea, workingCondition
}

func classifyParts(parts []string, prefixes PrefixDatabase) []classifiedPart {
	result := make([]classifiedPart, len(parts))
	for i, part := range parts {
		class, _ := prefixes.Lookup(part)
		result[i] = classifiedPart{value: part, class: class}
	}
	return result
}

func assignParts(parts []classifiedPart) (Callsign, bool) {
	switch len(parts) {
	case 1:
		if baseCallRank(parts[0].class) == 0 {
			return Callsign{}, false
		}
		return Callsign{BaseCall: parts[0].value}, true
	case 2:
		return assignTwoParts(parts[0], parts[1])
	default:
		return Callsign{}, false
	}
}

func assignTwoParts(first, second classifiedPart) (Callsign, bool) {
	firstRank := baseCallRank(first.class)
	secondRank := baseCallRank(second.class)
	switch {
	case firstRank > secondRank && isLocation(second.class):
		return Callsign{BaseCall: first.value, Suffix: second.value}, true
	case secondRank > firstRank && isLocation(first.class):
		return Callsign{Prefix: first.value, BaseCall: second.value}, true
	default:
		return Callsign{}, false
	}
}

func assignExactMatchParts(parts []classifiedPart) Callsign {
	baseIndex := 0
	for i, part := range parts {
		if baseCallRank(part.class) > baseCallRank(parts[baseIndex].class) {
			baseIndex = i
		}
	}
	return Callsign{
		Prefix:   joinParts(parts[:baseIndex]),
		BaseCall: parts[baseIndex].value,
		Suffix:   joinParts(parts[baseIndex+1:]),
	}
}

func joinParts(parts []classifiedPart) string {
	values := make([]string, len(parts))
	for i, part := range parts {
		values[i] = part.value
	}
	return strings.Join(values, "/")
}

func isExactMatch(s string, prefixes PrefixDatabase) bool {
	class, _ := prefixes.Lookup(s)
	return class == dxcc.ExactMatch
}

func baseCallRank(class dxcc.MatchClass) int {
	switch class {
	case dxcc.ExactMatch:
		return 3
	case dxcc.CallsignMatch:
		return 2
	case dxcc.CallsignShapedPrefixMatch:
		return 1
	default:
		return 0
	}
}

func isLocation(class dxcc.MatchClass) bool {
	return class == dxcc.PrefixMatch || class == dxcc.CallsignShapedPrefixMatch
}
