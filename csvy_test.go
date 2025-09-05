package csvy

import (
	"bytes"
	"strings"
	"testing"
)

func TestDecodeCSV(t *testing.T) {
	in := "a,b,c\n1,2,3\n"
	doc, err := Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Meta != nil {
		t.Fatalf("expected nil meta for plain CSV")
	}
	if len(doc.Data) != 2 || len(doc.Data[0]) != 3 {
		t.Fatalf("unexpected data: %#v", doc.Data)
	}
}

func TestDecodeCSVY(t *testing.T) {
	in := `---
title: "Example"
version: 1
---
a,b
1,2
`
	doc, err := Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Meta == nil || doc.Meta["title"] != "Example" {
		t.Fatalf("meta parse failed: %#v", doc.Meta)
	}
	if len(doc.Data) != 2 || doc.Data[1][0] != "1" {
		t.Fatalf("unexpected data: %#v", doc.Data)
	}
}

func TestDecodeCommentedYAML(t *testing.T) {
	in := `# title: Demo
# version: 3
a,b
1,2
`
	doc, err := Decode(strings.NewReader(in))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if doc.Meta == nil || doc.Meta["title"] != "Demo" {
		t.Fatalf("meta parse failed: %#v", doc.Meta)
	}
	if len(doc.Data) != 2 || doc.Data[1][1] != "2" {
		t.Fatalf("unexpected data: %#v", doc.Data)
	}
}

func TestRoundTrip(t *testing.T) {
	orig := &Document{
		Meta: map[string]any{"name": "demo", "n": 2},
		Data: [][]string{{"a", "b"}, {"1", "2"}},
	}
	var buf bytes.Buffer
	if err := Encode(&buf, orig); err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := Decode(&buf)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Meta["name"] != "demo" || got.Data[1][1] != "2" {
		t.Fatalf("mismatch after roundtrip: meta=%#v data=%#v", got.Meta, got.Data)
	}
}
