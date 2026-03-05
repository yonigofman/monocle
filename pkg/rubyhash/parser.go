package rubyhash

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

// RubyParser handles converting a Ruby Hash string into Go data structures
type RubyParser struct {
	input []rune
	pos   int
	err   error
}

func (p *RubyParser) peek() rune {
	if p.pos >= len(p.input) {
		return 0
	}
	return p.input[p.pos]
}

func (p *RubyParser) next() rune {
	r := p.peek()
	p.pos++
	return r
}

func (p *RubyParser) skipWhitespace() {
	for unicode.IsSpace(p.peek()) {
		p.next()
	}
}

func (p *RubyParser) ParseValue() interface{} {
	if p.err != nil {
		return nil
	}
	p.skipWhitespace()
	r := p.peek()
	switch {
	case r == '{':
		return p.parseHash()
	case r == '[':
		return p.parseArray()
	case r == '"' || r == '\'':
		return p.parseString()
	case r == ':':
		p.next() // skip ':'
		return p.parseSymbol()
	case unicode.IsDigit(r) || (r == '-' && p.pos+1 < len(p.input) && unicode.IsDigit(p.input[p.pos+1])):
		return p.parseNumber()
	case r == 0:
		return nil
	default:
		return p.parseBareWord()
	}
}

func (p *RubyParser) parseHash() map[string]interface{} {
	m := make(map[string]interface{})
	p.next() // skip '{'
	for {
		p.skipWhitespace()
		r := p.peek()
		if r == '}' {
			p.next()
			break
		}
		if r == 0 {
			p.err = fmt.Errorf("unexpected end of input in hash")
			break
		}

		keyRaw := p.ParseValue()
		if p.err != nil {
			break
		}
		key := fmt.Sprint(keyRaw)
		p.skipWhitespace()

		// Handle => or :
		r = p.peek()
		if r == '=' && p.pos+1 < len(p.input) && p.input[p.pos+1] == '>' {
			p.pos += 2
		} else if r == ':' {
			p.next()
		} else {
			// Ruby 1.9+ style {key: value} or old style {:key => value}
			// if we didn't find => or :, it might be a naked key in a hash that's not supported or just missing
		}

		val := p.ParseValue()
		if p.err != nil {
			break
		}
		m[key] = val

		p.skipWhitespace()
		if p.peek() == ',' {
			p.next()
		}
	}
	return m
}

func (p *RubyParser) parseArray() []interface{} {
	var arr []interface{}
	p.next() // skip '['
	for {
		p.skipWhitespace()
		r := p.peek()
		if r == ']' {
			p.next()
			break
		}
		if r == 0 {
			p.err = fmt.Errorf("unexpected end of input in array")
			break
		}

		val := p.ParseValue()
		if p.err != nil {
			break
		}
		arr = append(arr, val)
		p.skipWhitespace()
		if p.peek() == ',' {
			p.next()
		}
	}
	return arr
}

func (p *RubyParser) parseString() string {
	quote := p.next()
	var sb strings.Builder
	for p.pos < len(p.input) && p.peek() != quote {
		if p.peek() == '\\' {
			p.next() // skip \
			if p.pos < len(p.input) {
				sb.WriteRune(p.next())
			}
			continue
		}
		sb.WriteRune(p.next())
	}
	if p.peek() != quote {
		p.err = fmt.Errorf("unterminated string")
	} else {
		p.next() // skip closing quote
	}
	return sb.String()
}

func (p *RubyParser) parseSymbol() string {
	var sb strings.Builder
	// Handle :"quoted_symbol"
	if p.peek() == '"' || p.peek() == '\'' {
		return p.parseString()
	}
	for p.pos < len(p.input) {
		r := p.peek()
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' {
			sb.WriteRune(p.next())
		} else {
			break
		}
	}
	return sb.String()
}

func (p *RubyParser) parseBareWord() interface{} {
	var sb strings.Builder
	for p.pos < len(p.input) {
		r := p.peek()
		if unicode.IsSpace(r) || r == ',' || r == '}' || r == ']' || r == ':' || r == '=' || r == 0 {
			break
		}
		sb.WriteRune(p.next())
	}
	s := sb.String()
	switch s {
	case "nil":
		return nil
	case "true":
		return true
	case "false":
		return false
	}
	return s
}

func (p *RubyParser) parseNumber() interface{} {
	var sb strings.Builder
	hasDot := false
	for p.pos < len(p.input) {
		r := p.peek()
		if unicode.IsDigit(r) || r == '-' {
			sb.WriteRune(p.next())
		} else if r == '.' {
			hasDot = true
			sb.WriteRune(p.next())
		} else {
			break
		}
	}
	s := sb.String()
	if hasDot {
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			return f
		}
	} else {
		if i, err := strconv.ParseInt(s, 10, 64); err == nil {
			return i
		}
	}
	return s
}

// Parse parses a Ruby-formatted hash string into native Go types (map, slice, string, etc.)
func Parse(input string) (interface{}, error) {
	parser := &RubyParser{input: []rune(input)}
	val := parser.ParseValue()
	return val, parser.err
}
