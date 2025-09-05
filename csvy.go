package csvy

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	yaml "gopkg.in/yaml.v3"

	"github.com/tvc-amaffei/csvy/internal/textio"
)

var (
	// ErrMalformedFrontMatter indicates the front-matter fences weren't found as expected.
	ErrMalformedFrontMatter = errors.New("malformed csvy front-matter (expected --- YAML ---)")
)

// Decode reads CSV or CSVY from r and returns a Document.
// CSVY format:
//   ---\n
//   <yaml>\n
//   ---\n
//   <csv...>
// Also supports a commented-YAML variant: leading lines starting with # are
// collected and parsed as YAML until the first non-comment, non-empty line.
func Decode(r io.Reader) (*Document, error) {
	// slurp into memory
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	raw = textio.StripUTF8BOM(raw)

	// try fenced first
	parts := splitFrontMatter(string(raw))
	var meta map[string]any
	var csvPart string

	switch len(parts) {
	case 1:
		// no fences; maybe commented YAML or pure CSV
		y, rest, ok := splitCommentedYAML(parts[0])
		if ok {
			if strings.TrimSpace(y) != "" {
				if err := yaml.Unmarshal([]byte(y), &meta); err != nil {
					return nil, fmt.Errorf("%w: %v", ErrMalformedFrontMatter, err)
				}
			} else {
				meta = map[string]any{}
			}
			csvPart = rest
		} else {
			csvPart = parts[0]
		}
	case 3:
		yamlText := strings.TrimSpace(parts[1])
		if yamlText != "" {
			if err := yaml.Unmarshal([]byte(yamlText), &meta); err != nil {
				return nil, fmt.Errorf("%w: %v", ErrMalformedFrontMatter, err)
			}
		} else {
			meta = map[string]any{}
		}
		csvPart = parts[2]
	default:
		return nil, ErrMalformedFrontMatter
	}

	// parse CSV body
	reader := csv.NewReader(strings.NewReader(csvPart))
	reader.FieldsPerRecord = -1 // ragged rows allowed
	records, err := reader.ReadAll()
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return &Document{Meta: meta, Data: records}, nil
}

// Encode writes a CSVY (or plain CSV) to w.
// If doc.Meta != nil and WithFrontMatter(true) is set, YAML front-matter is written.
func Encode(w io.Writer, doc *Document, opts ...Option) error {
	o := defaultEncodeOpts()
	for _, fn := range opts {
		fn(o)
	}

	if o.UseFrontMatter && doc.Meta != nil {
		var buf bytes.Buffer
		buf.WriteString("---\n")
		enc := yaml.NewEncoder(&buf)
		enc.SetIndent(o.YamlIndent)
		if err := enc.Encode(doc.Meta); err != nil {
			_ = enc.Close()
			return err
		}
		_ = enc.Close()
		buf.WriteString("---\n")
		if _, err := w.Write(buf.Bytes()); err != nil {
			return err
		}
	}

	cw := csv.NewWriter(w)
	if o.Delimiter != 0 {
		cw.Comma = o.Delimiter
	}
	if err := cw.WriteAll(doc.Data); err != nil {
		return err
	}
	return nil
}

// ReadFile reads a CSV/CSVY file from disk.
func ReadFile(path string) (*Document, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Decode(f)
}

// WriteFile writes a CSVY (or CSV if Meta == nil) file atomically.
func WriteFile(path string, doc *Document, perm os.FileMode, opts ...Option) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := Encode(f, doc, opts...); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	return os.Chmod(path, perm)
}

// GuessExtension returns ".csvy" if Doc has meta (and we intend to write front-matter),
// otherwise ".csv".
func GuessExtension(doc *Document) string {
	if doc.Meta != nil {
		return ".csvy"
	}
	return ".csv"
}

// IsCSVYPath returns true if file extension suggests CSVY.
func IsCSVYPath(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".csvy" || ext == ".csvyaml"
}

// splitFrontMatter splits s into one or three parts by top-level '---' markers.
func splitFrontMatter(s string) []string {
	// normalize newlines
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")

	if strings.HasPrefix(s, "---\n") {
		rest := s[len("---\n"):]
		if idx := strings.Index(rest, "\n---\n"); idx >= 0 {
			yaml := rest[:idx]           // YAML content (without closing fence)
			body := rest[idx+len("\n---\n"):] // CSV body after closing fence
			return []string{"", yaml, body}
		}
		// malformed fence; treat as plain (single part)
	}
	return []string{s}
}

// splitCommentedYAML consumes a YAML block that is composed of leading comment lines starting with '#'
// and returns (yamlText, rest, true). If no such block is found, returns "", s, false.
func splitCommentedYAML(s string) (string, string, bool) {
	lines := strings.Split(s, "\n")
	i := 0
	// skip initial blank lines
	for i < len(lines) && strings.TrimSpace(lines[i]) == "" {
		i++
	}
	// if next line doesn't start with '#', no commented YAML
	if i >= len(lines) || !strings.HasPrefix(strings.TrimSpace(lines[i]), "#") {
		return "", s, false
	}
	var yamlLines []string
	for i < len(lines) {
		trim := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trim, "#") {
			// strip leading '#' and optional space
			trim = strings.TrimPrefix(trim, "#")
			if strings.HasPrefix(trim, " ") {
				trim = trim[1:]
			}
			yamlLines.append(trim)
			i++
			continue
		}
		break
	}
	yamlText := strings.Join(yamlLines, "\n")
	rest := strings.Join(lines[i:], "\n")
	return yamlText, rest, true
}
