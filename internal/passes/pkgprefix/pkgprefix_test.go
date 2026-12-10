package pkgprefix

import (
	"testing"

	"github.com/strictgo/strictgo/internal/reportingrules"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	analyzer := *Analyzer
	reportingrules.IgnoreGenerated(&analyzer)
	analysistest.Run(t, analysistest.TestData(), &analyzer, "web", "command", "unicodeprefix")
}
