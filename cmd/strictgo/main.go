package main

import (
	"os"

	"github.com/strictgo/strictgo/internal/analyzers"
	"github.com/strictgo/strictgo/internal/diff"
	"github.com/strictgo/strictgo/internal/reportingrules"
	"golang.org/x/tools/go/analysis/multichecker"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "diff" {
		os.Exit(diff.Run(os.Args[2:], os.Stdout, os.Stderr))
	}
	multichecker.Main(reportingrules.IgnoreGenerated(analyzers.All()...)...)
}
