package contextdiag

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/strictgo/strictgo/internal/passes/boolswitch"
	"github.com/strictgo/strictgo/internal/passes/nolocalfunc"
	"golang.org/x/tools/go/analysis"
)

func TestRunContext(t *testing.T) {
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "off")
	t.Setenv("GOPACKAGESDRIVER", "off")
	t.Chdir(t.TempDir())
	if err := os.WriteFile("go.mod", []byte("module example.com/context-test\n\ngo 1.27.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	source := `package example

func work(flag bool) {
	helper := func() {}
	switch flag {
	case true:
		helper()
	}
}
`
	if err := os.WriteFile("sample.go", []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	analyzers := []*analysis.Analyzer{boolswitch.Analyzer, nolocalfunc.Analyzer}
	var output bytes.Buffer
	code := Run([]string{"-boolswitch", "-context=0", "-color=never", "./..."}, analyzers, &output)
	if code != 3 {
		t.Fatalf("exit code %d:\n%s", code, &output)
	}
	got := output.String()
	for _, part := range []string{"sample.go:5:2: replace boolean switch with if statements and early returns [boolswitch]", "    in work", "5 >     switch flag {", "6 >     case true:", "8 >     }"} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in:\n%s", part, got)
		}
	}
	if strings.Contains(got, "nolocalfunc") || strings.Contains(got, ":= func") || strings.Contains(got, "\x1b") || strings.Contains(got, "^") {
		t.Errorf("unexpected output:\n%s", got)
	}
}
