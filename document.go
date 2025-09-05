package csvy

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
)

// Document is an in-memory representation of a CSVY (or CSV) file.
type Document struct {
	// Meta holds YAML front-matter (nil if none).
	Meta map[string]any
	// Data holds CSV records (including header row, if present).
	Data [][]string
}

// Option configures Encode behavior.
type Option func(*encodeOpts)

type encodeOpts struct {
	Delimiter      rune // default ','
	UseFrontMatter bool // write YAML front matter if Meta != nil
	YamlIndent     int  // spaces for YAML indentation
}

func defaultEncodeOpts() *encodeOpts {
	return &encodeOpts{
		Delimiter:      ',',
		UseFrontMatter: true,
		YamlIndent:     2,
	}
}

// WithDelimiter sets the CSV delimiter (e.g., ';' or '\t').
func WithDelimiter(r rune) Option { return func(o *encodeOpts) { o.Delimiter = r } }

// WithFrontMatter toggles YAML front matter emission if Meta is non-nil.
func WithFrontMatter(enable bool) Option { return func(o *encodeOpts) { o.UseFrontMatter = enable } }

// WithYAMLIndent sets YAML indentation (default 2).
func WithYAMLIndent(n int) Option { return func(o *encodeOpts) { o.YamlIndent = n } }

// ToCSV marshals only the CSV section (no YAML).
func (d *Document) ToCSV(delim rune) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	if delim != 0 {
		w.Comma = delim
	}
	if err := w.WriteAll(d.Data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Validate does a basic shape validation (consistent column counts).
func (d *Document) Validate() error {
	if len(d.Data) == 0 {
		return nil
	}
	cols := len(d.Data[0])
	for i, row := range d.Data[1:] {
		if len(row) != cols {
			return fmt.Errorf("row %d: expected %d columns, got %d", i+2, cols, len(row))
		}
	}
	return nil
}

// Rows returns a simple iterator over rows.
func (d *Document) Rows() func() (row []string, ok bool) {
	i := 0
	return func() ([]string, bool) {
		if i >= len(d.Data) {
			return nil, false
		}
		r := d.Data[i]
		i++;
		return r, true
	}
}

// WriteCSV writes just CSV rows (no YAML) to w.
func (d *Document) WriteCSV(w io.Writer, delim rune) error {
	data, err := d.ToCSV(delim)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}
