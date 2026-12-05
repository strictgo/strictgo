// Package limitscope defines an Analyzer that flags opportunities to reduce
// scope.
package limitscope

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "limitscope",
	Doc:      "hints and fixes to reduce scope",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	inspector, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		// explicit check: should never be false due to inspect.Analyzer dependency
		return nil, fmt.Errorf("unexpected type: %T", pass.ResultOf[inspect.Analyzer])
	}
	inspector.Preorder([]ast.Node{(*ast.BlockStmt)(nil)}, func(n ast.Node) {
		block := n.(*ast.BlockStmt)
		check(pass, block.List)
		checkDeferredTimes(pass, block.List)
	})
	return nil, nil
}

func check(pass *analysis.Pass, list []ast.Stmt) {
	for index := range len(list) - 1 {
		assign, ok := list[index].(*ast.AssignStmt)
		if !ok {
			continue
		}
		if assign.Tok != token.DEFINE {
			continue
		}
		if len(assign.Lhs) != 1 {
			continue
		}
		name, ok := assign.Lhs[0].(*ast.Ident)
		if !ok || name.Name != "err" {
			continue
		}
		variable := pass.TypesInfo.Defs[name]
		if variable == nil {
			continue
		}

		ifStmt, ok := list[index+1].(*ast.IfStmt)
		if !ok {
			continue
		}

		if ifStmt.Init != nil {
			continue
		}

		comparison, ok := ast.Unparen(ifStmt.Cond).(*ast.BinaryExpr)
		if !ok || comparison.Op != token.NEQ {
			continue
		}
		left := ast.Unparen(comparison.X)
		right := ast.Unparen(comparison.Y)
		if pass.TypesInfo.Types[left].IsNil() {
			left, right = right, left
		}
		checked, ok := left.(*ast.Ident)
		if !ok || pass.TypesInfo.Uses[checked] != variable || !pass.TypesInfo.Types[right].IsNil() {
			continue
		}
		if !usedOnlyIn(pass.TypesInfo, variable, ifStmt) {
			continue
		}

		pass.Report(analysis.Diagnostic{
			Pos:     assign.Pos(),
			End:     ifStmt.Cond.Pos(),
			Message: "inline err assignment and check to reduce scope",
		})
	}
}
