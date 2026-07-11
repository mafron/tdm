package scanner

// Implements: SPEC-009, SPEC-022, SPEC-023, SPEC-024

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"

	"github.com/mafron/tdm/internal/model"
)

func scanGoFileAST(path string) ([]model.TestLink, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var links []model.TestLink
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !isTestFunc(fn) {
			continue
		}

		specIDs := extractVerifiesFromDoc(fn.Doc)
		if len(specIDs) == 0 {
			continue
		}

		links = append(links, model.TestLink{
			File:    path,
			Func:    fn.Name.Name,
			SpecIDs: specIDs,
		})

		for _, sub := range extractSubtests(fn) {
			links = append(links, model.TestLink{
				File:    path,
				Func:    fn.Name.Name + "/" + sub,
				SpecIDs: specIDs,
			})
		}
	}
	return links, nil
}

func isTestFunc(fn *ast.FuncDecl) bool {
	if fn.Recv != nil {
		return false
	}
	name := fn.Name.Name
	if !strings.HasPrefix(name, "Test") &&
		!strings.HasPrefix(name, "Benchmark") &&
		!strings.HasPrefix(name, "Fuzz") {
		return false
	}
	if fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
		return false
	}
	param := fn.Type.Params.List[0]
	star, ok := param.Type.(*ast.StarExpr)
	if !ok {
		return false
	}
	sel, ok := star.X.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return ident.Name == "testing" &&
		(sel.Sel.Name == "T" || sel.Sel.Name == "B" || sel.Sel.Name == "F")
}

var astVerifiesPattern = regexp.MustCompile(`(?i)Verifies:\s*(.+)$`)

func extractVerifiesFromDoc(doc *ast.CommentGroup) []string {
	if doc == nil {
		return nil
	}
	var ids []string
	for _, c := range doc.List {
		text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		m := astVerifiesPattern.FindStringSubmatch(text)
		if m == nil {
			continue
		}
		for _, id := range strings.Split(m[1], ",") {
			if id = strings.TrimSpace(id); id != "" {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func extractSubtests(fn *ast.FuncDecl) []string {
	var names []string
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Run" {
			return true
		}
		if len(call.Args) < 2 {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		name := strings.Trim(lit.Value, `"`)
		names = append(names, name)
		return true
	})
	return names
}
