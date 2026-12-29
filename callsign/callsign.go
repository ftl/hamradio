// Package callsign implements a representation and handling of callsigns.
package callsign

import (
	"bytes"
	"strings"
	"sync"

	"github.com/ftl/hamradio/dxcc"
)

// Callsign represents a callsign consisting of a base call, a prefix, a suffix, the call area and the working condition:
// Prefix/BaseCall/Suffix/CallArea/WorkingCondition: K/DL1ABC/9/p
// Prefix, suffix, call area and working condition are optional and may be empty.
type Callsign struct {
	Prefix           string
	BaseCall         string
	Suffix           string
	CallArea         string
	WorkingCondition string
}

var NoCallsign Callsign = Callsign{}

var defaultParser = sync.OnceValues(func() (*Parser, error) {
	prefixes, _, err := dxcc.DefaultPrefixes(false)
	if err != nil {
		return nil, err
	}
	return NewParser(prefixes), nil
})

// MustParse parses a callsign from a string. The function panics if the parsing fails.
func MustParse(s string) Callsign {
	result, err := Parse(s)
	if err != nil {
		panic(err)
	}
	return result
}

// Parse parses a callsign from a string.
func Parse(s string) (Callsign, error) {
	parser, err := defaultParser()
	if err != nil {
		return Callsign{}, err
	}
	return parser.Parse(s)
}

func (callsign Callsign) String() string {
	var buffer bytes.Buffer

	if callsign.Prefix != "" {
		buffer.WriteString(callsign.Prefix)
		buffer.WriteString("/")
	}
	buffer.WriteString(callsign.BaseCall)
	if callsign.Suffix != "" {
		buffer.WriteString("/")
		buffer.WriteString(callsign.Suffix)
	}
	if callsign.CallArea != "" {
		buffer.WriteString("/")
		buffer.WriteString(callsign.CallArea)
	}
	if callsign.WorkingCondition != "" {
		buffer.WriteString("/")
		buffer.WriteString(strings.ToLower(callsign.WorkingCondition))
	}
	return buffer.String()
}

// FindAll returns all callsigns that are contained in the given string.
func FindAll(s string) []Callsign {
	parser, err := defaultParser()
	if err != nil {
		return []Callsign{}
	}
	return parser.FindAll(s)
}
