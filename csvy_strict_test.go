package csvy

import (
	"strings"
	"testing"
)

func TestDecodeStrict_WithDialectAndSchema(t *testing.T) {
	in := `---
dialect:
  delimiter: ";"
  header: true
schema:
  fields:
    - name: name
      type: string
    - name: age
      type: integer
---
name;age
Ada;37
Bob;41
`

	doc, errs := DecodeStrict(strings.NewReader(in))
	if doc == nil {
		t.Fatalf("doc is nil")
	}
	if len(errs) != 0 {
		t.Fatalf("expected no errors, got %v", errs)
	}
	// basic shape
	if got := len(doc.Data); got != 3 {
		t.Fatalf("expected 3 rows, got %d", got)
	}
}

func TestDecodeStrict_TypeErrors(t *testing.T) {
	in := `---
schema:
  fields:
    - name: active
      type: boolean
    - name: price
      type: number
---
active,price
yes,12.3
maybe,abc
`

	_, errs := DecodeStrict(strings.NewReader(in))
	if len(errs) == 0 {
		t.Fatalf("expected type errors, got none")
	}
	// should flag the "maybe" boolean and "abc" number
	foundBool := false
	foundNum := false
	for _, e := range errs {
		if se, ok := e.(StrictError); ok {
			if se.Field == "active" {
				foundBool = true
			}
			if se.Field == "price" {
				foundNum = true
			}
		}
	}
	if !foundBool || !foundNum {
		t.Fatalf("missing expected errors; have: %v", errs)
	}
}
