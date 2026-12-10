// Package pkgprefix flags exported package-level names that repeat the package name.
package pkgprefix

import (
	"go/ast"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "pkgprefix",
	Doc:  "avoid repeating the package name in exported package-level identifiers",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	packageName := pass.Pkg.Name()
	if packageName == "main" {
		return nil, nil
	}
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		object := scope.Lookup(name)
		if !object.Exported() || !repeatsPackage(name, packageName) {
			continue
		}
		file := pass.Fset.File(object.Pos())
		if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
			continue
		}
		pass.Reportf(object.Pos(), "%s.%s repeats the package name", packageName, name)
	}
	return nil, nil
}

// Require a distinct exported suffix: log.LogEntry repeats the package name,
// whereas log.Logarithm and log.Log2 do not have a removable word prefix.
func repeatsPackage(name, packageName string) bool {
	var end int
	for range packageName {
		_, size := utf8.DecodeRuneInString(name[end:])
		if size == 0 {
			return false
		}
		end += size
	}
	return strings.EqualFold(name[:end], packageName) && ast.IsExported(strings.TrimLeft(name[end:], "_"))
}
