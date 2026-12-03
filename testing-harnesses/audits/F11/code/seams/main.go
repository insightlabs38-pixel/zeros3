// seams inventories process-global state that root tests mutate: package-level variables assigned
// from *_test.go, os.Setenv/t.Setenv/os.Chdir calls and t.Parallel use. It is a screen for which
// tests cannot share one process or run concurrently; each hit is checked by reading the test.
//
//	go run . DIR > seams.tsv
package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	dir := os.Args[1]
	fset := token.NewFileSet()
	files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	pkgVars := map[string]string{} // name -> file
	parsed := map[string]*ast.File{}
	for _, f := range files {
		af, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		parsed[f] = af
		for _, d := range af.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, s := range g.Specs {
					for _, n := range s.(*ast.ValueSpec).Names {
						pkgVars[n.Name] = filepath.Base(f)
					}
				}
			}
		}
	}
	type hit struct{ test, kind, target, file string }
	var hits []hit
	for f, af := range parsed {
		if !strings.HasSuffix(f, "_test.go") {
			continue
		}
		for _, d := range af.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			locals := map[string]bool{}
			restored := map[string]bool{}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				var body ast.Node
				switch x := n.(type) {
				case *ast.DeferStmt:
					body = x
				case *ast.CallExpr:
					if s, ok := x.Fun.(*ast.SelectorExpr); ok && s.Sel.Name == "Cleanup" {
						body = x
					}
				}
				if body != nil {
					ast.Inspect(body, func(m ast.Node) bool {
						if id, ok := m.(*ast.Ident); ok {
							restored[id.Name] = true
						}
						return true
					})
				}
				return true
			})
			ast.Inspect(fd, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.AssignStmt:
					if x.Tok == token.DEFINE {
						for _, l := range x.Lhs {
							if id, ok := l.(*ast.Ident); ok {
								locals[id.Name] = true
							}
						}
					}
				case *ast.ValueSpec:
					for _, id := range x.Names {
						locals[id.Name] = true
					}
				case *ast.Field:
					for _, id := range x.Names {
						locals[id.Name] = true
					}
				}
				return true
			})
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.AssignStmt:
					if x.Tok == token.DEFINE {
						return true
					}
					for _, l := range x.Lhs {
						var id *ast.Ident
						switch e := l.(type) {
						case *ast.Ident:
							id = e
						case *ast.SelectorExpr:
							id, _ = e.X.(*ast.Ident)
						case *ast.IndexExpr:
							id, _ = e.X.(*ast.Ident)
						}
						if id != nil && !locals[id.Name] {
							if src, ok := pkgVars[id.Name]; ok {
								kind := "global-assign"
								if !restored[id.Name] {
									kind = "global-assign-unrestored"
								}
								hits = append(hits, hit{fd.Name.Name, kind, id.Name + " (" + src + ")", filepath.Base(f)})
							}
						}
					}
				case *ast.CallExpr:
					if s, ok := x.Fun.(*ast.SelectorExpr); ok {
						if p, ok := s.X.(*ast.Ident); ok {
							switch {
							case p.Name == "os" && (s.Sel.Name == "Setenv" || s.Sel.Name == "Unsetenv" || s.Sel.Name == "Chdir"):
								hits = append(hits, hit{fd.Name.Name, "os." + s.Sel.Name, "", filepath.Base(f)})
							case s.Sel.Name == "Setenv" || s.Sel.Name == "Chdir":
								hits = append(hits, hit{fd.Name.Name, p.Name + "." + s.Sel.Name, "", filepath.Base(f)})
							case s.Sel.Name == "Parallel":
								hits = append(hits, hit{fd.Name.Name, "Parallel", "", filepath.Base(f)})
							}
						}
					}
				}
				return true
			})
		}
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].kind != hits[j].kind {
			return hits[i].kind < hits[j].kind
		}
		if hits[i].target != hits[j].target {
			return hits[i].target < hits[j].target
		}
		return hits[i].test < hits[j].test
	})
	fmt.Println("func\tkind\ttarget\tfile")
	for _, h := range hits {
		fmt.Printf("%s\t%s\t%s\t%s\n", h.test, h.kind, h.target, h.file)
	}
}
