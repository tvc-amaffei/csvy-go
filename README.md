# csvy (Go)

CSVY parser/encoder for Go: **CSV with YAML front-matter**.

Spec: http://csvy.org/

```csv
---
title: "Example"
version: 1
---
name,age
Ada,37
Bob,41
```

## Install

```bash
go get github.com/tvc-amaffei/csvy
```

## Usage

```go
doc, err := csvy.ReadFile("people.csvy")
if err != nil { panic(err) }

// read meta
fmt.Println(doc.Meta["title"])

// iterate rows
for next := doc.Rows(); ; {
    row, ok := next()
    if !ok { break }
    fmt.Println(row)
}

// write back as CSVY
if err := csvy.WriteFile("out.csvy", doc, 0o644); err != nil { panic(err) }
```

CLI:

```bash
go run ./cmd/csvyctl meta people.csvy
go run ./cmd/csvyctl to-csv people.csvy people.csv
go run ./cmd/csvyctl to-csvy people.csv people.csvy
```

## Status

- ✅ Parse CSVY (YAML front-matter fenced by `---`) and plain CSV
- ✅ Parse a **commented-YAML** variant (leading `#` lines) commonly used so CSV parsers ignore meta
- ✅ Encode CSVY with YAML front-matter (indent configurable)
- ✅ UTF-8 BOM stripping
- ✅ Delimiter selection when writing
- ✅ Basic validation helpers (column count check)
- ⏳ Future: streaming reader/writer, dialect hints, Frictionless Table Schema validation
