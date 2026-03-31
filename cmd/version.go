package main

// These variables are overwritten at build time by GoReleaser via -ldflags.
// When built with `go build` directly they report sensible development defaults.
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)
