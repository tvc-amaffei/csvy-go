package csvy

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// DecodeStrict reads input, interprets YAML front-matter to pick up dialect & schema,
// parses CSV accordingly, and validates. Returns the Document and any validation errors.
func DecodeStrict(r io.Reader) (*Document, []error) {
	_, meta, csvBody, err := readWithFrontMatter(r) // defined in csvy.go
	if err != nil {
		return nil, []error{err}
	}

	// resolve dialect + schema from meta
	var dialect Dialect
	var schema Schema
	if meta != nil {
		if v, ok := meta["dialect"]; ok {
			_ = mapTo(v, &dialect)
		}
		if v, ok := meta["schema"]; ok {
			_ = mapTo(v, &schema)
		}
	}

	// configure CSV reader per dialect
	reader := csv.NewReader(strings.NewReader(csvBody))
	reader.FieldsPerRecord = -1
	if d := strings.TrimSpace(dialect.Delimiter); d != "" {
		rs := []rune(d)
		if len(rs) == 1 {
			reader.Comma = rs[0]
		}
	}

	records, err := reader.ReadAll()
	if err != nil {
		return nil, []error{fmt.Errorf("csv parse: %w", err)}
	}
	doc := &Document{Meta: meta, Data: records}

	// validate (shape + schema)
	errs := ValidateStrict(doc, &dialect, &schema)
	return doc, errs
}

// ValidateStrict checks column counts and (if provided) schema types.
func ValidateStrict(doc *Document, dialect *Dialect, schema *Schema) []error {
	var errs []error
	rows := doc.Data
	if len(rows) == 0 {
		return nil
	}

	cols := len(rows[0])
	for i, row := range rows[1:] {
		if len(row) != cols {
			errs = append(errs, StrictError{
				Row: i + 2, Column: 0, Msg: fmt.Sprintf("expected %d columns, got %d", cols, len(row)),
			})
		}
	}

	// schema checks
	if schema != nil && len(schema.Fields) > 0 {
		var header []string
		haveHeader := true
		if dialect != nil && dialect.Header != nil {
			haveHeader = *dialect.Header
		}
		if haveHeader {
			header = rows[0]
			if len(header) < len(schema.Fields) {
				errs = append(errs, StrictError{
					Row: 1, Msg: fmt.Sprintf("header has %d columns but schema has %d fields", len(header), len(schema.Fields)),
				})
			}
		} else {
			header = make([]string, len(rows[0]))
			for i := range header {
				header[i] = fmt.Sprintf("col%d", i+1)
			}
		}

		// name → column index
		colIndex := make([]int, len(schema.Fields))
		for i, f := range schema.Fields {
			idx := indexOf(header, f.Name)
			if idx < 0 {
				if haveHeader {
					errs = append(errs, StrictError{
						Row: 1, Field: f.Name, Msg: "field not found in header",
					})
				}
				idx = i // positional fallback
			}
			colIndex[i] = idx
		}

		startRow := 1
		if haveHeader {
			startRow = 2
		}
		for r := startRow; r <= len(rows); r++ {
			row := rows[r-1]
			for i, f := range schema.Fields {
				c := colIndex[i]
				if c < 0 || c >= len(row) {
					errs = append(errs, StrictError{
						Row: r, Column: c + 1, Field: f.Name, Msg: "missing column",
					})
					continue
				}
				val := row[c]
				if !checkType(f.Type, val) {
					errs = append(errs, StrictError{
						Row: r, Column: c + 1, Field: f.Name,
						Msg: fmt.Sprintf("value %q is not %s", val, strings.ToLower(f.Type)),
					})
				}
			}
		}
	}
	return errs
}

// --- small shared helpers ---

func indexOf(xs []string, want string) int {
	for i, x := range xs {
		if x == want {
			return i
		}
	}
	return -1
}

// mapTo: cheap generic-map → struct via JSON roundtrip (keeps stdlib-only).
func mapTo(v any, out any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}
