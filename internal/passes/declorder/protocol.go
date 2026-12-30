package declorder

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// A private adapter implementing an external interface can be plumbing for a
// file's sole free function rather than part of its primary API. Only reorder
// such a group when all its explicit type uses belong to that function or the
// group itself. In particular, a type in the function's signature is not private
// implementation plumbing even if its name is unexported.
func checkProtocolOrder(pass *analysis.Pass, file *ast.File, entrypoints map[types.Object]bool) map[ast.Decl]bool {
	entry := soleFreeFunction(file)
	if entry == nil || entrypoints[pass.TypesInfo.Defs[entry.Name]] || entry.Name.Name == "main" || entry.Name.Name == "init" ||
		constructorName(entry.Name.Name) || constructorType(pass.TypesInfo, entry) != nil {
		return nil
	}
	parts := privateTypeParts(pass.TypesInfo, file)
	adapters := protocolAdapters(pass, entry.Body, parts)
	if len(adapters) == 0 {
		return nil
	}
	support := ownedSupport(pass.TypesInfo, entry.Body, parts, adapters)
	var early []string
	methods := make(map[ast.Decl]bool)
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			typ := spec.(*ast.TypeSpec)
			object := pass.TypesInfo.Defs[typ.Name]
			if !support[object] {
				continue
			}
			var beforeEntry bool
			for _, part := range parts[object] {
				beforeEntry = beforeEntry || part.Pos() < entry.Pos()
				if method, ok := part.(*ast.FuncDecl); ok {
					methods[method] = true
				}
			}
			if beforeEntry {
				early = append(early, typ.Name.Name)
			}
		}
	}
	if len(early) != 0 {
		pass.Reportf(entry.Name.Pos(), "%s must appear before its supporting declarations (%s)", entry.Name.Name, strings.Join(early, ", "))
	}
	return methods
}

func soleFreeFunction(file *ast.File) *ast.FuncDecl {
	var entry *ast.FuncDecl
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil {
			continue
		}
		if entry != nil || function.Body == nil {
			return nil
		}
		entry = function
	}
	return entry
}

func privateTypeParts(info *types.Info, file *ast.File) map[types.Object][]ast.Node {
	parts := make(map[types.Object][]ast.Node)
	for _, declaration := range file.Decls {
		group, ok := declaration.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE || group.Lparen.IsValid() {
			continue
		}
		for _, spec := range group.Specs {
			typ := spec.(*ast.TypeSpec)
			if !typ.Name.IsExported() && !typ.Assign.IsValid() {
				parts[info.Defs[typ.Name]] = []ast.Node{typ}
			}
		}
	}
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok {
			if owner := receiverOwner(info, function); len(parts[owner]) != 0 {
				parts[owner] = append(parts[owner], function)
			}
		}
	}
	return parts
}

func receiverOwner(info *types.Info, method *ast.FuncDecl) *types.TypeName {
	if method.Recv == nil {
		return nil
	}
	if typ := namedType(info.TypeOf(method.Recv.List[0].Type)); typ != nil {
		return typ.Obj()
	}
	return nil
}

func protocolAdapters(pass *analysis.Pass, body *ast.BlockStmt, parts map[types.Object][]ast.Node) []types.Object {
	var adapters []types.Object
	ast.Inspect(body, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		callee := typeutil.StaticCallee(pass.TypesInfo, call)
		if callee == nil || callee.Pkg() == nil || callee.Pkg() == pass.Pkg {
			return true
		}
		signature, ok := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
		if !ok || signature.Variadic() || signature.Params().Len() != len(call.Args) {
			return true
		}
		for index, argument := range call.Args {
			param := signature.Params().At(index).Type()
			iface, ok := param.Underlying().(*types.Interface)
			if !ok || iface.NumMethods() == 0 {
				continue
			}
			arg := pass.TypesInfo.TypeOf(argument)
			if named := namedType(arg); named != nil && len(parts[named.Obj()]) == named.NumMethods()+1 &&
				named.NumMethods() == iface.NumMethods() && types.Implements(arg, iface) {
				adapters = append(adapters, named.Obj())
			}
		}
		return true
	})
	return adapters
}

func ownedSupport(info *types.Info, body *ast.BlockStmt, parts map[types.Object][]ast.Node, pending []types.Object) map[types.Object]bool {
	allowedUses := make(map[*ast.Ident]bool)
	ast.Inspect(body, func(node ast.Node) bool {
		if name, ok := node.(*ast.Ident); ok {
			allowedUses[name] = true
		}
		return true
	})
	support := make(map[types.Object]bool)
	for len(pending) != 0 {
		object := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if support[object] {
			continue
		}
		support[object] = true
		for _, part := range parts[object] {
			ast.Inspect(part, func(node ast.Node) bool {
				name, ok := node.(*ast.Ident)
				if !ok {
					return true
				}
				allowedUses[name] = true
				referenced := info.Uses[name]
				if len(parts[referenced]) == 1 && !support[referenced] {
					// Follow private data types, but not arbitrary method groups.
					if named, ok := referenced.Type().(*types.Named); ok && named.NumMethods() == 0 {
						pending = append(pending, referenced)
					}
				}
				return true
			})
		}
	}
	for name, object := range info.Uses {
		if support[object] && !allowedUses[name] {
			return nil
		}
	}
	return support
}
