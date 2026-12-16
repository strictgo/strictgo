package contextdiag

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

const resetColor = "\x1b[0m"

type renderOptions struct {
	context  int
	maxLines int
	function bool
	color    bool
}

func printResults(output io.Writer, graph *checker.Graph, options renderOptions) int {
	findings := collectFindings(graph)
	cwd, _ := os.Getwd()
	sources := make(map[string]*sourceFile)
	for _, item := range findings {
		file := item.pkg.Fset.File(item.Pos)
		var source *sourceFile
		if file != nil {
			var cached bool
			source, cached = sources[file.Name()]
			if !cached {
				source = readSource(file.Name(), options.color)
				sources[file.Name()] = source
			}
		}
		if _, err := io.WriteString(output, renderFinding(item, file, source, cwd, options)); err != nil {
			return 1
		}
	}
	failures := make(map[string]bool)
	for action := range graph.All() {
		if action.Err != nil {
			failures[fmt.Sprintf("%s: %s", action, action.Err)] = true
		}
	}
	for _, failure := range slices.Sorted(maps.Keys(failures)) {
		fmt.Fprintln(output, failure)
	}
	if len(failures) != 0 {
		return 1
	}
	if len(findings) != 0 {
		return 3
	}
	return 0
}

type finding struct {
	analyzer string
	pkg      *packages.Package
	analysis.Diagnostic
}

func collectFindings(graph *checker.Graph) []finding {
	type key struct {
		start, end token.Position
		analyzer   string
		message    string
	}
	seen := make(map[key]bool)
	var findings []finding
	for _, action := range graph.Roots {
		for _, diagnostic := range action.Diagnostics {
			files := action.Package.Fset
			start := files.PositionFor(diagnostic.Pos, false)
			end := files.PositionFor(diagnostic.End, false)
			identity := key{start: start, end: end, analyzer: action.Analyzer.Name, message: diagnostic.Message}
			if !seen[identity] {
				seen[identity] = true
				findings = append(findings, finding{action.Analyzer.Name, action.Package, diagnostic})
			}
		}
	}
	slices.SortFunc(findings, func(left, right finding) int {
		start := left.pkg.Fset.PositionFor(left.Pos, false)
		other := right.pkg.Fset.PositionFor(right.Pos, false)
		return cmp.Or(cmp.Compare(start.Filename, other.Filename), cmp.Compare(start.Offset, other.Offset),
			cmp.Compare(left.analyzer, right.analyzer), cmp.Compare(left.Message, right.Message),
			cmp.Compare(left.pkg.Fset.PositionFor(left.End, false).Offset, right.pkg.Fset.PositionFor(right.End, false).Offset))
	})
	return findings
}

func renderFinding(item finding, file *token.File, source *sourceFile, cwd string, options renderOptions) string {
	var out strings.Builder
	if file == nil {
		return fmt.Sprintf("%s [%s]\n", item.Message, item.analyzer)
	}
	position := file.PositionFor(item.Pos, false)
	position.Filename = displayPath(position.Filename, cwd)
	fmt.Fprintf(&out, "%s: %s [%s]\n", position, item.Message, item.analyzer)
	if options.function {
		if name := enclosingFunction(item.pkg.Syntax, item.Pos); name != "" {
			fmt.Fprintf(&out, "    in %s\n", name)
		}
	}
	if source == nil || len(source.data) != file.Size() || file.LineCount() == 0 {
		return out.String()
	}
	start := file.Offset(item.Pos)
	end := start
	if item.End > item.Pos && item.pkg.Fset.File(item.End) == file {
		end = file.Offset(item.End)
	}
	last := file.PositionFor(file.Pos(max(start, end-1)), false).Line
	sections := excerptLines(position.Line, last, file.LineCount(), options)
	gutter := len(strconv.Itoa(sections[len(sections)-1].last))
	out.WriteByte('\n')
	for index, section := range sections {
		if index > 0 {
			omitted := section.first - sections[index-1].last - 1
			fmt.Fprintf(&out, "%*s… %d lines omitted\n", gutter+5, "", omitted)
		}
		for delta := range section.last - section.first + 1 {
			line := section.first + delta
			writeSourceLine(&out, source, file, line, gutter, position.Line <= line && line <= last, start, end, options.color)
		}
	}
	out.WriteByte('\n')
	return out.String()
}

func displayPath(path, cwd string) string {
	relative, err := filepath.Rel(cwd, path)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return path
	}
	return relative
}

func enclosingFunction(files []*ast.File, position token.Pos) string {
	for _, file := range files {
		if position < file.Pos() || position >= file.End() {
			continue
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if ok && function.Pos() <= position && position < function.End() {
				if function.Recv != nil {
					return "(" + types.ExprString(function.Recv.List[0].Type) + ")." + function.Name.Name
				}
				return function.Name.Name
			}
		}
	}
	return ""
}

type lineRange struct {
	first int
	last  int
}

func excerptLines(first, last, total int, options renderOptions) []lineRange {
	length := last - first + 1
	if length > options.maxLines {
		head := (options.maxLines + 1) / 2
		tail := options.maxLines - head
		return []lineRange{{first, first + head - 1}, {last - tail + 1, last}}
	}
	spare := options.maxLines - length
	before := min(options.context, first-1)
	after := min(options.context, total-last)
	if before > spare/2 || after > spare/2 {
		before = min(before, spare/2+spare%2)
		after = min(after, spare-before)
		before = min(options.context, first-1, spare-after)
	}
	return []lineRange{{first - before, last + after}}
}
