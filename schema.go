package csvy

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Dialect: subset of Frictionless dialect hints.
type Dialect struct {
	Delimiter  string `yaml:"delimiter,omitempty"`  // e.g. "," or ";"
	Header     *bool  `yaml:"header,omitempty"`     // whether the first row is a header
	QuoteChar  string `yaml:"quoteChar,omitempty"`  // (not enforced yet)
	EscapeChar string `yaml:"escapeChar,omitempty"` // (not enforced yet)
}

// Schema (small subset)
type Schema struct {
	Fields []Field `yaml:"fields,omitempty"`
}

type Field struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"` // string|integer|number|boolean|date|datetime
}

// StrictError captures a validation error with context.
type StrictError struct {
	Row    int
	Column int
	Field  string
	Msg    string
}

func (e StrictError) Error() string {
	loc := fmt.Sprintf("row=%d col=%d", e.Row, e.Column)
	if e.Field != "" {
		loc += " field=" + e.Field
	}
	return loc + ": " + e.Msg
}

// ---- Type checks ----

func isInteger(s string) bool {
	if s == "" {
		return true
	}
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

func isNumber(s string) bool {
	if s == "" {
		return true
	}
	_, err := strconv.ParseFloat(s, 64)
	return err == nil
}

func isBoolean(s string) bool {
	if s == "" {
		return true
	}
	switch strings.ToLower(s) {
	case "true", "false", "1", "0", "t", "f", "yes", "no", "y", "n":
		return true
	default:
		return false
	}
}

func isDate(s string) bool {
	if s == "" {
		return true
	}
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

func isDateTime(s string) bool {
	if s == "" {
		return true
	}
	if _, err := time.Parse(time.RFC3339, s); err == nil {
		return true
	}
	_, err := time.Parse("2006-01-02 15:04:05", s)
	return err == nil
}

func checkType(kind, s string) bool {
	switch strings.ToLower(kind) {
	case "string", "":
		return true
	case "integer":
		return isInteger(s)
	case "number":
		return isNumber(s)
	case "boolean":
		return isBoolean(s)
	case "date":
		return isDate(s)
	case "datetime", "datetimez", "timestamp":
		return isDateTime(s)
	default:
		return true // unknown type -> don't hard-fail
	}
}
