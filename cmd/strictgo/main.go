package main

import (
	"os"

	"github.com/strictgo/strictgo/internal/analyzers"
	"github.com/strictgo/strictgo/internal/contextdiag"
	"github.com/strictgo/strictgo/internal/diff"
	"github.com/strictgo/strictgo/internal/reportingrules"
	"golang.org/x/tools/go/analysis/multichecker"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "diff" {
		os.Exit(diff.Run(os.Args[2:], os.Stdout, os.Stderr))
	}
	registered := reportingrules.IgnoreGenerated(analyzers.All()...)
	if len(os.Args) > 1 && os.Args[1] == "context" {
		os.Exit(contextdiag.Run(os.Args[2:], registered, os.Stderr))
	}
	multichecker.Main(registered...)
}
