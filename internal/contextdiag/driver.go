// Package contextdiag runs and renders contextual diagnostics for strictgo.
package contextdiag

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// Run implements strictgo context. Like the compact driver, it returns 3 for
// findings, 1 for analysis failures, and 2 for invalid flags.
func Run(args []string, analyzers []*analysis.Analyzer, output io.Writer) int {
	flags := flag.NewFlagSet("strictgo context", flag.ContinueOnError)
	flags.SetOutput(output)
	flags.Usage = func() {
		fmt.Fprintln(output, "Usage: strictgo context [flags] [packages...]")
		flags.PrintDefaults()
	}
	var options renderOptions
	flags.IntVar(&options.context, "context", 2, "number of surrounding lines")
	flags.IntVar(&options.maxLines, "max-lines", 12, "maximum source lines shown per diagnostic")
	flags.BoolVar(&options.function, "function", true, "show the enclosing function or method")
	color := flags.String("color", "auto", "ANSI syntax highlighting: auto, always, or never")
	var tests bool
	flags.BoolVar(&tests, "test", true, "analyze test files")
	enableFlags := make(map[string]*bool)
	for _, analyzer := range analyzers {
		enableFlags[analyzer.Name] = flags.Bool(analyzer.Name, false, "enable "+analyzer.Name+" analysis")
		analyzer.Flags.VisitAll(func(option *flag.Flag) {
			flags.Var(option.Value, analyzer.Name+"."+option.Name, option.Usage)
		})
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if options.context < 0 || options.maxLines < 2 {
		fmt.Fprintln(output, "strictgo context: -context must be non-negative and -max-lines must be at least 2")
		return 2
	}
	switch *color {
	case "auto":
		options.color = terminalColor(output)
	case "always":
		options.color = true
	case "never":
	default:
		fmt.Fprintln(output, "strictgo context: -color must be auto, always, or never")
		return 2
	}
	patterns := flags.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	selected := selectAnalyzers(flags, analyzers, enableFlags)
	return analyze(patterns, selected, tests, output, options)
}

// Use the multichecker selection policy: any explicit true value selects only
// the enabled analyzers; otherwise, exclude just the explicit false values.
func selectAnalyzers(flags *flag.FlagSet, all []*analysis.Analyzer, enableFlags map[string]*bool) []*analysis.Analyzer {
	explicit := make(map[string]bool)
	var anyEnabled bool
	flags.Visit(func(option *flag.Flag) {
		if value := enableFlags[option.Name]; value != nil {
			explicit[option.Name] = true
			anyEnabled = anyEnabled || *value
		}
	})
	var selected []*analysis.Analyzer
	for _, analyzer := range all {
		if anyEnabled && *enableFlags[analyzer.Name] || !anyEnabled && !explicit[analyzer.Name] {
			selected = append(selected, analyzer)
		}
	}
	return selected
}

func analyze(patterns []string, analyzers []*analysis.Analyzer, tests bool, output io.Writer, options renderOptions) int {
	mode := packages.LoadSyntax | packages.NeedModule
	if needsFacts(analyzers, make(map[*analysis.Analyzer]bool)) {
		mode = packages.LoadAllSyntax | packages.NeedModule
	}
	loaded, err := packages.Load(&packages.Config{Mode: mode, Tests: tests}, patterns...)
	if err != nil {
		fmt.Fprintln(output, "strictgo context:", err)
		return 1
	}
	if len(loaded) == 0 {
		fmt.Fprintln(output, "strictgo context: no packages matched")
		return 1
	}
	var loadFailed bool
	packages.Visit(loaded, nil, func(pkg *packages.Package) {
		for _, problem := range pkg.Errors {
			fmt.Fprintln(output, problem)
			loadFailed = true
		}
		if pkg.Module != nil && pkg.Module.Error != nil {
			fmt.Fprintln(output, pkg.Module.Error.Err)
			loadFailed = true
		}
	})
	if loadFailed {
		return 1
	}
	graph, err := checker.Analyze(analyzers, loaded, nil)
	if err != nil {
		fmt.Fprintln(output, "strictgo context:", err)
		return 1
	}
	return printResults(output, graph, options)
}

func needsFacts(analyzers []*analysis.Analyzer, seen map[*analysis.Analyzer]bool) bool {
	for _, analyzer := range analyzers {
		if !seen[analyzer] {
			seen[analyzer] = true
			if len(analyzer.FactTypes) != 0 || needsFacts(analyzer.Requires, seen) {
				return true
			}
		}
	}
	return false
}

func terminalColor(output io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	file, ok := output.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
