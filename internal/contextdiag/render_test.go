package contextdiag

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/packages"
)

func TestMultilineRange(t *testing.T) {
	text := "package example\n\ntype service struct{}\n\nfunc (server *service) work() {\n\tbefore()\n\tprintln(\"字\",\n\t\t\"ok\",\n\t)\n\tafter()\n}\n"
	start := strings.Index(text, "println") + len("print")
	end := strings.Index(text, "\t)\n") + len("\t)\n")
	got := renderExample(t, text, start, end, renderOptions{context: 1, maxLines: 12, function: true})
	want := `source.go:7:7: test diagnostic [example]
    in (*service).work

   6       before()
   7 >     println("字",
                ^^^^^^^^
   8 >         "ok",
   9 >     )
  10       after()

`
	if got != want {
		t.Errorf("rendered:\n%s\nwant:\n%s", got, want)
	}
}

func TestPointDiagnosticWithColor(t *testing.T) {
	text := "package example\nfunc work() {\n\tprintln(\"hi\") // greeting\n}\n"
	start := strings.Index(text, `"hi"`)
	got := renderExample(t, text, start, -1, renderOptions{maxLines: 2, color: true})
	for _, part := range []string{"source.go:3:10", "\x1b[32m\"hi\"", "\x1b[2m// greeting", "\x1b[1;31m^\x1b[0m"} {
		if !strings.Contains(got, part) {
			t.Errorf("expected %q in %q", part, got)
		}
	}
	if strings.Contains(got, "in work") || strings.Contains(got, "func work") {
		t.Errorf("unexpected function name or surrounding context: %s", got)
	}
}

func TestTruncatedExcerpt(t *testing.T) {
	text := "package example\nfunc work() {\n" + strings.Repeat("\tprintln(1)\n", 10) + "}\n"
	start := strings.Index(text, "println")
	end := strings.LastIndex(text, "println") + len("println(1)")
	got := renderExample(t, text, start, end, renderOptions{context: 100, maxLines: 4})
	if !strings.Contains(got, "… 6 lines omitted") || strings.Count(got, "println(1)") != 4 {
		t.Errorf("long diagnostic was not truncated:\n%s", got)
	}
	text = "package example\nfunc work() {\n\tprintln(\"" + strings.Repeat("a", 200) + "target" + strings.Repeat("b", 200) + "\")\n}\n"
	start = strings.Index(text, "target")
	end = start + len("target")
	got = renderExample(t, text, start, end, renderOptions{maxLines: 2})
	if !strings.Contains(got, " > …") || !strings.Contains(got, "target") || !strings.Contains(got, "^^^^^^\n") || strings.Contains(got, strings.Repeat("b", 120)) {
		t.Errorf("long line should be clipped around the offending range:\n%s", got)
	}
}

func TestPhysicalSourceWithLineDirective(t *testing.T) {
	text := "package example\n//line nonexistent.go:100\nvar number = 0\n"
	start := strings.Index(text, "number")
	got := renderExample(t, text, start, start+len("number"), renderOptions{maxLines: 2})
	if !strings.Contains(got, "source.go:3:5") || !strings.Contains(got, "3 > var number = 0") {
		t.Errorf("expected physical source position:\n%s", got)
	}
}

func renderExample(tb testing.TB, text string, start, end int, options renderOptions) string {
	tb.Helper()
	directory := tb.TempDir()
	files := token.NewFileSet()
	syntax, err := parser.ParseFile(files, filepath.Join(directory, "source.go"), text, parser.ParseComments)
	if err != nil {
		tb.Fatal(err)
	}
	file := files.File(syntax.Pos())
	item := finding{
		analyzer:   "example",
		pkg:        &packages.Package{Fset: files, Syntax: []*ast.File{syntax}},
		Diagnostic: analysis.Diagnostic{Pos: file.Pos(start), Message: "test diagnostic"},
	}
	if end >= 0 {
		item.End = file.Pos(end)
	}
	source := &sourceFile{data: text}
	if options.color {
		source.spans = syntaxSpans([]byte(text))
	}
	return renderFinding(item, file, source, directory, options)
}
