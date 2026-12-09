// Package namedreceiver requires a name for every method receiver.
package namedreceiver

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "namedreceiver",
	Doc:  "require named method receivers even when unused",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, declaration := range file.Decls {
			method, ok := declaration.(*ast.FuncDecl)
			if !ok || method.Recv == nil {
				continue
			}
			for _, field := range method.Recv.List {
				if len(field.Names) == 0 {
					pass.Reportf(field.Pos(), "give the method receiver a name")
				}
				for _, name := range field.Names {
					if name.Name == "_" {
						pass.Reportf(name.Pos(), "give the method receiver a name")
					}
				}
			}
		}
	}
	return nil, nil
}
