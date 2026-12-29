package callsign

import (
	"fmt"
	"strings"

	"github.com/ftl/hamradio/dxcc"
)

type PrefixDatabase interface {
	Lookup(part string) (dxcc.MatchClass, []dxcc.Prefix)
	Find(s string) ([]dxcc.Prefix, bool)
	FindARRLCompliant(s string) ([]dxcc.Prefix, bool)
}

type Parser struct {
	prefixes PrefixDatabase
}

func NewParser(prefixes PrefixDatabase) *Parser {
	return &Parser{prefixes: prefixes}
}

func (p *Parser) Parse(s string) (Callsign, error) {
	result, ok := parse(strings.ToUpper(strings.TrimSpace(s)), p.prefixes)
	if !ok {
		return Callsign{}, fmt.Errorf("%q is not a valid callsign", s)
	}
	return result, nil
}

func (p *Parser) MustParse(s string) Callsign {
	result, err := p.Parse(s)
	if err != nil {
		panic(err)
	}
	return result
}

func (p *Parser) FindAll(s string) []Callsign {
	tokens := strings.FieldsFunc(strings.ToUpper(s), isTokenSeparator)

	callsigns := make([]Callsign, 0, len(tokens))
	for _, token := range tokens {
		callsign, err := p.Parse(token)
		if err == nil {
			callsigns = append(callsigns, callsign)
		}
	}
	return callsigns
}

func (p *Parser) Entity(callsign Callsign) ([]dxcc.Prefix, bool) {
	return entity(callsign, p.prefixes, false)
}

func (p *Parser) EntityARRLCompliant(callsign Callsign) ([]dxcc.Prefix, bool) {
	return entity(callsign, p.prefixes, true)
}

func isTokenSeparator(r rune) bool {
	isCallsignRune := (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '/'
	return !isCallsignRune
}
