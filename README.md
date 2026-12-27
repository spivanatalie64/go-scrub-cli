go-scrub-cli
============

CLI wrapper for the [go-scrub](https://github.com/ssrathi/go-scrub) library:
scrubs sensitive string fields from JSON on stdin (or a file) and writes the
scrubbed JSON to stdout, so secrets stay out of log output without anyone
writing a Go program per use.

go-scrub itself is a library — not a binary, and not in the AUR — so
`go install github.com/ssrathi/go-scrub@latest` can never work. This is the
binary it should have been.

Usage

    echo '{"user":"alice","token":"abc"}' | go-scrub-cli -fields token
    # {"token":"********","user":"alice"}

    go-scrub-cli -fields token -mask REDACTED < input.json > output.json
    go-scrub-cli -file audit.log -fields pass,secret

Flags

    -fields   comma-separated field names to scrub (case-insensitive). Default: password
    -mask     replacement string for scrubbed values. Default: ********
    -file     input file to scrub. Defaults to stdin

Only string values are scrubbed; numbers, bools, and nulls are left alone,
matching go-scrub's behavior. Field names are matched case-insensitively at
any nesting depth.
