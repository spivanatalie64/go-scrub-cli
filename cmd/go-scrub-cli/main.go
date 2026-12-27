package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "go-scrub-cli:", err)
	os.Exit(1)
}

func main() {
	fields := flag.String("fields", "password", "comma-separated field names to scrub (case-insensitive)")
	mask := flag.String("mask", "********", "replacement string for scrubbed values")
	infile := flag.String("file", "", "input file to scrub; defaults to stdin")
	flag.Parse()

	var r io.Reader = os.Stdin
	if *infile != "" {
		f, err := os.Open(*infile)
		if err != nil {
			fatal(err)
		}
		defer f.Close()
		r = f
	}

	data, err := io.ReadAll(r)
	if err != nil {
		fatal(err)
	}

	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		fatal(err)
	}

	fieldsToScrub := map[string]bool{}
	for _, f := range strings.Split(*fields, ",") {
		f = strings.TrimSpace(f)
		if f != "" {
			fieldsToScrub[strings.ToLower(f)] = true
		}
	}

	scrub(v, fieldsToScrub, *mask)

	out, err := json.Marshal(v)
	if err != nil {
		fatal(err)
	}
	fmt.Println(string(out))
}

// scrub walks a decoded JSON tree and replaces string values whose object key
// matches one of the fieldsToScrub entries at any nesting depth.
//
// go-scrub only scrubs exported Go struct fields, and CLI input is arbitrary
// JSON — there's no Go struct to reflect over. Walking the decoded map/slice tree
// directly gives the same result: passwords, tokens, and other secrets are
// replaced before the JSON is written to logs.
func scrub(v interface{}, fieldsToScrub map[string]bool, mask string) interface{} {
	switch tv := v.(type) {
	case map[string]interface{}:
		for key, val := range tv {
			if fieldsToScrub[strings.ToLower(key)] {
				// Only strings get scrubbed — numbers, bools, and nulls are left untouched,
				// matching go-scrub's behavior.
				if s, ok := val.(string); ok && s != "" {
					tv[key] = mask
				}
				continue
			}
			tv[key] = scrub(val, fieldsToScrub, mask)
		}
		return tv
	case []interface{}:
		for i := range tv {
			tv[i] = scrub(tv[i], fieldsToScrub, mask)
		}
		return tv
	default:
		return v
	}
}
