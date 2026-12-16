// Package nolocalfunc flags function literals stored in local variables.
package nolocalfunc

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "nolocalfunc",
	Doc:  "prefer named functions or methods with explicit dependencies over local function literals",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				if len(node.Lhs) == len(node.Rhs) {
					for index, destination := range node.Lhs {
						if name, ok := ast.Unparen(destination).(*ast.Ident); ok {
							checkAssignment(pass, name, node.Rhs[index])
						}
					}
				}
			case *ast.ValueSpec:
				if len(node.Names) == len(node.Values) {
					for index, name := range node.Names {
						checkAssignment(pass, name, node.Values[index])
					}
				}
			}
			return true
		})
	}
	return nil, nil
}

func checkAssignment(pass *analysis.Pass, name *ast.Ident, source ast.Expr) {
	variable, ok := pass.TypesInfo.ObjectOf(name).(*types.Var)
	if !ok || name.Name == "_" || variable.Pkg() != pass.Pkg || variable.Parent() == nil || variable.Parent() == pass.Pkg.Scope() {
		return
	}
	for {
		switch expression := ast.Unparen(source).(type) {
		case *ast.FuncLit:
			pass.Reportf(expression.Pos(), "anonymous function assigned to local variable %q; use a named unexported function or method with explicit dependencies", name.Name)
			return
		case *ast.CallExpr:
			// A conversion still stores the literal; an ordinary call can
			// use it directly as a callback.
			if len(expression.Args) != 1 || !pass.TypesInfo.Types[ast.Unparen(expression.Fun)].IsType() {
				return
			}
			source = expression.Args[0]
		default:
			return
		}
	}
}
