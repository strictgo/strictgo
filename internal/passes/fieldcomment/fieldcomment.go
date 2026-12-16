// Package fieldcomment flags standalone field comments that don't match a struct's style.
package fieldcomment

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "fieldcomment",
	Doc:  "flag leading field comments when at least half the struct's field declarations lack them",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			if structure, ok := node.(*ast.StructType); ok {
				checkFields(pass, structure.Fields.List)
			}
			return true
		})
	}
	return nil, nil
}

func checkFields(pass *analysis.Pass, fields []*ast.Field) {
	var comments []*ast.CommentGroup
	for _, field := range fields {
		if field.Doc.Text() != "" {
			comments = append(comments, field.Doc)
		}
	}
	if len(comments) > len(fields)-len(comments) {
		return
	}
	for _, comment := range comments {
		pass.Report(analysis.Diagnostic{
			Pos:     comment.Pos(),
			End:     comment.End(),
			Message: "field comment is inconsistent with the lack of leading comments on other fields",
		})
	}
}
