//go:build ignore

// slice REPO OUT FILE_test.go...: writes to OUT one test file with the named files' declarations and all that they need of the
// other test files of REPO, so that a changed engine is built and tested in a minute and a gigabyte less.
package main

import (
	"bytes"
	"go/ast"
	"go/build/constraint"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

type decl struct {
	file  string
	src   []byte
	names []string
	uses  map[string]bool
	pkgs  map[string]bool
}

func main() {
	repo, out, want := os.Args[1], os.Args[2], os.Args[3:]
	fset := token.NewFileSet()
	files, _ := filepath.Glob(filepath.Join(repo, "*_test.go"))
	byName, methods := map[string]*decl{}, map[string][]*decl{}
	type method struct {
		of string
		*decl
	}
	byMethod := map[string][]method{} // for those that tests add to the engine's own types
	imports := map[string]string{}    // name used -> spec
	var todo []*decl
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			panic(err)
		}
		if line, _, _ := strings.Cut(string(data), "\n"); constraint.IsGoBuild(line) {
			x, err := constraint.Parse(line)
			if err != nil || !x.Eval(func(t string) bool { return t == runtime.GOOS || t == runtime.GOARCH || t == "unix" }) {
				continue
			}
		}
		file, err := parser.ParseFile(fset, f, data, parser.SkipObjectResolution)
		if err != nil {
			panic(err)
		}
		for _, i := range file.Imports {
			p := strings.Trim(i.Path.Value, `"`)
			name, spec := p[strings.LastIndexByte(p, '/')+1:], i.Path.Value
			if i.Name != nil {
				name, spec = i.Name.Name, i.Name.Name+" "+spec
			} else if name == "v2" {
				name = filepath.Base(filepath.Dir(p))
			}
			if imports[name] == "" || slices.Contains(want, filepath.Base(f)) {
				imports[name] = spec
			}
		}
		for _, d := range file.Decls {
			g, isGen := d.(*ast.GenDecl)
			if isGen && g.Tok == token.IMPORT {
				continue
			}
			from, to := d.Pos(), d.End()
			x := &decl{file: filepath.Base(f), src: data[fset.Position(from).Offset:fset.Position(to).Offset], uses: map[string]bool{}, pkgs: map[string]bool{}}
			ast.Inspect(d, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					x.uses[id.Name] = true
				}
				if s, ok := n.(*ast.SelectorExpr); ok {
					if id, ok := s.X.(*ast.Ident); ok {
						x.pkgs[id.Name] = true
					}
				}
				return true
			})
			if isGen {
				for _, s := range g.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						x.names = append(x.names, s.Name.Name)
					case *ast.ValueSpec:
						for _, n := range s.Names {
							x.names = append(x.names, n.Name)
						}
					}
				}
			} else if fn := d.(*ast.FuncDecl); fn.Recv != nil {
				t := fn.Recv.List[0].Type
				for {
					if s, ok := t.(*ast.StarExpr); ok {
						t = s.X
					} else if s, ok := t.(*ast.IndexExpr); ok {
						t = s.X
					} else {
						break
					}
				}
				n := t.(*ast.Ident).Name
				methods[n] = append(methods[n], x)
				byMethod[fn.Name.Name] = append(byMethod[fn.Name.Name], method{n, x})
			} else {
				x.names = []string{fn.Name.Name}
			}
			for _, n := range x.names {
				if n != "_" && n != "init" {
					byName[n] = x
				}
			}
			if slices.Contains(want, x.file) {
				todo = append(todo, x)
			}
		}
	}
	seen, used := map[*decl]bool{}, map[string]bool{}
	var body bytes.Buffer
	for len(todo) > 0 {
		x := todo[0]
		if todo = todo[1:]; seen[x] {
			continue
		}
		seen[x] = true
		body.Write(x.src)
		body.WriteString("\n\n")
		for n := range x.uses {
			if y := byName[n]; y != nil {
				todo = append(todo, y)
			}
			for _, m := range byMethod[n] {
				if byName[m.of] == nil {
					todo = append(todo, m.decl)
				}
			}
		}
		for n := range x.pkgs {
			used[n] = true
		}
		for _, n := range x.names {
			todo = append(todo, methods[n]...)
		}
	}
	var head bytes.Buffer
	head.WriteString("package main\n\nimport (\n")
	done := map[string]bool{}
	for n, spec := range imports {
		if used[n] && !done[spec] {
			head.WriteString(spec + "\n")
			done[spec] = true
		}
	}
	head.WriteString(")\n\n")
	src, err := format.Source(append(head.Bytes(), body.Bytes()...))
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(out, src, 0o644); err != nil {
		panic(err)
	}
}
