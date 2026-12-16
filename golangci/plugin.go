// Package golangci registers strictgo as a golangci-lint module plugin.
package golangci

import (
	"fmt"

	"github.com/golangci/plugin-module-register/register"
	"github.com/strictgo/strictgo/internal/analyzers"
	"github.com/strictgo/strictgo/internal/reportingrules"
	"golang.org/x/tools/go/analysis"
)

type settings struct {
	Enable []string `json:"enable"`
}

type plugin struct {
	selected []*analysis.Analyzer
}

func newPlugin(raw any) (*plugin, error) {
	config, err := register.DecodeSettings[settings](raw)
	if err != nil {
		return nil, err
	}
	all := analyzers.All()
	if len(config.Enable) == 0 {
		return &plugin{selected: all}, nil
	}
	byName := make(map[string]*analysis.Analyzer)
	for _, analyzer := range all {
		byName[analyzer.Name] = analyzer
	}
	var selected []*analysis.Analyzer
	for _, name := range config.Enable {
		analyzer, ok := byName[name]
		if !ok {
			return nil, fmt.Errorf("unknown or repeated strictgo analyzer %q", name)
		}
		selected = append(selected, analyzer)
		delete(byName, name)
	}
	return &plugin{selected: selected}, nil
}

func (p *plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	var registered []*analysis.Analyzer
	for _, analyzer := range p.selected {
		registered = append(registered, reportingrules.WithGeneratedFilter(analyzer))
	}
	return registered, nil
}

func (p *plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}

func init() {
	register.Plugin("strictgo", func(raw any) (register.LinterPlugin, error) {
		return newPlugin(raw)
	})
}
