package dxcc

import (
	"regexp"
	"strings"
)

type MatchClass int

const (
	NoMatch MatchClass = iota
	PrefixMatch
	CallsignShapedPrefixMatch
	CallsignMatch
	ExactMatch
)

var (
	callsignShapeExpression = regexp.MustCompile(`^[0-9]?[A-Z]+[0-9]+[A-Z]+$`)
	prefixShapeExpression   = regexp.MustCompile(`^[0-9]?[A-Z]+[0-9]*$`)
)

func (prefixes Prefixes) Lookup(part string) (MatchClass, []Prefix) {
	normalPart := strings.ToUpper(strings.TrimSpace(part))
	if pseudoEntryExpression.MatchString(normalPart) {
		return NoMatch, nil
	}
	if exactEntries := prefixes.exactEntries(normalPart); len(exactEntries) > 0 {
		return ExactMatch, exactEntries
	}

	switch {
	case callsignShapeExpression.MatchString(normalPart):
		return prefixes.lookupCallsignShaped(normalPart)
	case prefixShapeExpression.MatchString(normalPart):
		return prefixes.lookupPrefixShaped(normalPart)
	default:
		return NoMatch, nil
	}
}

func (prefixes Prefixes) exactEntries(part string) []Prefix {
	var result []Prefix
	for _, prefix := range prefixes.items[part] {
		if prefix.NeedsExactMatch {
			result = append(result, prefix)
		}
	}
	return result
}

func (prefixes Prefixes) lookupCallsignShaped(part string) (MatchClass, []Prefix) {
	matches, found := prefixes.find(part, false)
	switch {
	case !found:
		return NoMatch, nil
	case strings.EqualFold(matches[0].Prefix, part):
		return CallsignShapedPrefixMatch, matches
	default:
		return CallsignMatch, matches
	}
}

func (prefixes Prefixes) lookupPrefixShaped(part string) (MatchClass, []Prefix) {
	matches, found := prefixes.find(part, false)
	if !found {
		return NoMatch, nil
	}
	return PrefixMatch, matches
}
