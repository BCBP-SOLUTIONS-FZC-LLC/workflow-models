package dsl

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ErrInvalidCondition is returned, wrapped, by ParseCondition for an
// expression outside the supported grammar.
var ErrInvalidCondition = errors.New("dsl: invalid condition expression")

var jsonNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

type conditionKind int

const (
	kindString conditionKind = iota
	kindNumber
	kindBool
)

// Condition is a parsed ExclusiveBranch.ConditionExpression: one field of the
// producing task's result compared with one literal.
type Condition struct {
	// Field is the key read from the task's result.
	Field string
	// Negated is true for "!=".
	Negated bool

	kind    conditionKind
	literal string
	number  float64
}

// ParseCondition parses the one expression form a branch condition may take:
//
//	[=] field (= | == | !=) literal
//
// field starts with a letter or underscore and continues with letters,
// digits, '_', '.' or '-'. literal is a double-quoted string (with \" and \\
// escapes), a number in JSON syntax, or true or false. The optional leading "=" is the
// designer's expression marker. Anything else, including an empty or
// whitespace-only expression, wraps ErrInvalidCondition.
func ParseCondition(expr string) (Condition, error) {
	s := strings.TrimSpace(expr)
	s = strings.TrimSpace(strings.TrimPrefix(s, "="))
	if s == "" {
		return Condition{}, invalidCondition(expr, "empty")
	}

	end := 0
	for end < len(s) && isFieldByte(s[end], end == 0) {
		end++
	}
	if end == 0 {
		return Condition{}, invalidCondition(expr, "no field name")
	}
	c := Condition{Field: s[:end]}
	rest := strings.TrimSpace(s[end:])

	switch {
	case strings.HasPrefix(rest, "!="):
		c.Negated = true
		rest = rest[2:]
	case strings.HasPrefix(rest, "=="):
		rest = rest[2:]
	case strings.HasPrefix(rest, "="):
		rest = rest[1:]
	default:
		return Condition{}, invalidCondition(expr, "expected =, == or != after the field")
	}
	rest = strings.TrimSpace(rest)

	if err := c.parseLiteral(rest); err != nil {
		return Condition{}, invalidCondition(expr, err.Error())
	}
	return c, nil
}

func (c *Condition) parseLiteral(s string) error {
	switch {
	case s == "":
		return errors.New("no value after the operator")
	case s[0] == '"':
		text, err := unquote(s)
		if err != nil {
			return err
		}
		c.kind, c.literal = kindString, text
	case s == "true" || s == "false":
		c.kind, c.literal = kindBool, s
	default:
		n, err := strconv.ParseFloat(s, 64)
		if !jsonNumber.MatchString(s) || err != nil {
			return errors.New("the value is not a double-quoted string, a number, true or false")
		}
		c.kind, c.literal, c.number = kindNumber, s, n
	}
	return nil
}

func unquote(s string) (string, error) {
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
			if i >= len(s) || (s[i] != '"' && s[i] != '\\') {
				return "", errors.New(`the only escapes are \" and \\`)
			}
			b.WriteByte(s[i])
		case '"':
			if i != len(s)-1 {
				return "", errors.New("text after the closing quote")
			}
			return b.String(), nil
		default:
			b.WriteByte(s[i])
		}
	}
	return "", errors.New("the string is not closed")
}

func isFieldByte(b byte, first bool) bool {
	switch {
	case b >= 'a' && b <= 'z', b >= 'A' && b <= 'Z', b == '_':
		return true
	case first:
		return false
	default:
		return b >= '0' && b <= '9' || b == '.' || b == '-'
	}
}

func invalidCondition(expr, why string) error {
	return fmt.Errorf("%w %q: %s", ErrInvalidCondition, expr, why)
}

// Matches reports whether values satisfy the condition. A field that is
// absent or nil is unequal to every literal, so "==" is false and "!=" is
// true.
func (c Condition) Matches(values map[string]any) bool {
	actual, present := values[c.Field]
	if !present || actual == nil {
		return c.Negated
	}
	return c.equals(actual) != c.Negated
}

func (c Condition) equals(actual any) bool {
	switch c.kind {
	case kindNumber:
		n, ok := asNumber(actual)
		return ok && n == c.number
	case kindBool:
		b, ok := actual.(bool)
		return ok && strconv.FormatBool(b) == c.literal
	case kindString:
		return fmt.Sprint(actual) == c.literal
	default:
		return false
	}
}

func asNumber(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}
