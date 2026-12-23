package main

import (
	"os"

	"github.com/asymmetric-effort/iMessageSlurp/cmd"
)

// Version and CommitHash are set via ldflags at build time.
var (
	Version    = "dev"
	CommitHash = "unknown"
)

func main() {
	if err := cmd.Execute(Version, CommitHash); err != nil {
		os.Exit(1)
	}
}
