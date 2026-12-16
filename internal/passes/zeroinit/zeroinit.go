// Package zeroinit flags redundant local zero-value initializers for basic types.
package zeroinit

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "zeroinit",
	Doc:  "use local var declarations instead of explicit basic-type zero initializers",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		// These statement positions cannot be replaced with a var declaration.
		noFix := make(map[ast.Stmt]bool)
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.IfStmt:
				noFix[node.Init] = true
			case *ast.ForStmt:
				noFix[node.Init] = true
				noFix[node.Post] = true
			case *ast.SwitchStmt:
				noFix[node.Init] = true
			case *ast.TypeSwitchStmt:
				noFix[node.Init] = true
			case *ast.LabeledStmt:
				noFix[node.Stmt] = true
			}
			return true
		})

		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.AssignStmt:
				if node.Tok != token.DEFINE || len(node.Lhs) != len(node.Rhs) {
					break
				}
				for i, lhs := range node.Lhs {
					if name, ok := lhs.(*ast.Ident); ok {
						reportZero(pass, file, name, node.Rhs[i], node, len(node.Lhs) == 1 && !noFix[node], "var ")
					}
				}
			case *ast.GenDecl:
				if node.Tok != token.VAR {
					break
				}
				for _, spec := range node.Specs {
					value := spec.(*ast.ValueSpec)
					if len(value.Names) != len(value.Values) {
						continue
					}
					for i, name := range value.Names {
						reportZero(pass, file, name, value.Values[i], value, len(value.Names) == 1, "")
					}
				}
			}
			return true
		})
	}
	return nil, nil
}

func reportZero(pass *analysis.Pass, file *ast.File, name *ast.Ident, value ast.Expr, declaration ast.Node, fix bool, prefix string) {
	obj := pass.TypesInfo.Defs[name]
	// Package initializers are out of scope and can affect initialization
	// order even when the expression is constant, as in len(array).
	if name.Name == "_" || obj == nil || obj.Parent() == pass.Pkg.Scope() || !isZero(pass.TypesInfo.Types[value]) {
		return
	}
	if _, ok := obj.Type().Underlying().(*types.Basic); !ok {
		return
	}
	diagnostic := analysis.Diagnostic{
		Pos:     value.Pos(),
		End:     value.End(),
		Message: "omit explicit zero-value initializer for " + name.Name + "; use a var declaration",
	}
	if !fix {
		pass.Report(diagnostic)
		return
	}
	typeName := types.TypeString(obj.Type(), func(pkg *types.Package) string {
		return qualifierFor(file, pass.Pkg, pkg)
	})
	// A predeclared type or import qualifier may be shadowed here.
	resolved, err := types.Eval(pass.Fset, pass.Pkg, declaration.Pos(), typeName)
	if err != nil {
		pass.Report(diagnostic)
		return
	}
	if resolved.IsType() && types.Identical(resolved.Type, obj.Type()) {
		replacement := prefix + name.Name + " " + typeName
		diagnostic.SuggestedFixes = []analysis.SuggestedFix{{
			Message: "Use a var declaration",
			TextEdits: []analysis.TextEdit{{
				Pos:     declaration.Pos(),
				End:     declaration.End(),
				NewText: []byte(replacement),
			}},
		}}
	}
	pass.Report(diagnostic)
}

func qualifierFor(file *ast.File, current, imported *types.Package) string {
	if imported == current {
		return ""
	}
	for _, imp := range file.Imports {
		path, _ := strconv.Unquote(imp.Path.Value)
		if path != imported.Path() || imp.Name == nil {
			continue
		}
		if imp.Name.Name == "." {
			return ""
		}
		return imp.Name.Name
	}
	return imported.Name()
}

func isZero(value types.TypeAndValue) bool {
	if value.Value == nil {
		return false
	}
	switch value.Value.Kind() {
	case constant.Bool:
		return !constant.BoolVal(value.Value)
	case constant.String:
		return constant.StringVal(value.Value) == ""
	case constant.Int, constant.Float, constant.Complex:
		return constant.Compare(value.Value, token.EQL, constant.MakeInt64(0))
	}
	return false
}
