package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/tvc-amaffei/csvy-go"
)

func usage() {
	fmt.Fprintf(os.Stderr, "csvyctl <command> [args]\n")
	fmt.Fprintf(os.Stderr, "Commands:\n")
	fmt.Fprintf(os.Stderr, "  meta <file>           # print JSON metadata (or {})\n")
	fmt.Fprintf(os.Stderr, "  to-csv <in> <out>     # write only CSV body\n")
	fmt.Fprintf(os.Stderr, "  to-csvy <in> <out>    # ensure CSVY (preserve meta if present)\n")
	os.Exit(2)
}

func main() {
	flag.Usage = usage
	flag.Parse()
	args := flag.Args()
	if len(args) < 1 {
		usage()
	}

	switch args[0] {
	case "meta":
		if len(args) != 2 {
			usage()
		}
		doc, err := csvy.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		if doc.Meta == nil {
			fmt.Println("{}")
			return
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(doc.Meta)

	case "to-csv":
		if len(args) != 3 {
			usage()
		}
		doc, err := csvy.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		out := &csvy.Document{Data: doc.Data}
		if err := csvy.WriteFile(args[2], out, 0o644, csvy.WithFrontMatter(false)); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

	case "to-csvy":
		if len(args) != 3 {
			usage()
		}
		doc, err := csvy.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
		// ensure meta (empty map if none)
		if doc.Meta == nil {
			doc.Meta = map[string]any{}
		}
		if err := csvy.WriteFile(args[2], doc, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}

	default:
		usage()
	}
}
