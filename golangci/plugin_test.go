package golangci

import (
	"testing"

	"github.com/golangci/plugin-module-register/register"
	"github.com/strictgo/strictgo/internal/analyzers"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestRegisteredPlugin(t *testing.T) {
	constructor, err := register.GetPlugin("strictgo")
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := constructor(nil)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.GetLoadMode() != register.LoadModeTypesInfo {
		t.Fatal("strictgo requires full type information")
	}
	registered, err := loaded.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if err := analysis.Validate(registered); err != nil {
		t.Fatal(err)
	}
	all := analyzers.All()
	if len(registered) != len(all) {
		t.Fatalf("got %d analyzers, want %d", len(registered), len(all))
	}
	for index, analyzer := range registered {
		if analyzer == all[index] || analyzer.Name != all[index].Name {
			t.Errorf("expected a copy of %q, got %v", all[index].Name, analyzer)
		}
	}
}

func TestEnabledAnalyzers(t *testing.T) {
	loaded, err := newPlugin(map[string]any{"enable": []string{"nolocalfunc", "nilresult"}})
	if err != nil {
		t.Fatal(err)
	}
	registered, err := loaded.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(registered) != 2 || registered[0].Name != "nolocalfunc" || registered[1].Name != "nilresult" {
		t.Fatalf("unexpected analyzers: %v", registered)
	}
	for _, analyzer := range registered {
		analysistest.Run(t, analysistest.TestData(), analyzer, analyzer.Name)
	}
}

func TestInvalidSettings(t *testing.T) {
	for _, raw := range []map[string]any{
		{"unexpected": true},
		{"enable": "nilresult"},
		{"enable": []string{"unknown"}},
		{"enable": []string{"nilresult", "nilresult"}},
	} {
		if _, err := newPlugin(raw); err != nil {
			continue
		}
		t.Errorf("accepted invalid settings: %v", raw)
	}
}
