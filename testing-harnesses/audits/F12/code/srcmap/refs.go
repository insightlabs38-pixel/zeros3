package main

// refs mode: name-based reachability of top-level functions and methods.
// A declared name with zero non-declaration identifier uses in zeros3.go is
// "test-only" if *_test.go files use it, else "unreferenced". Name-based,
// so it is conservative: a common method name used anywhere counts as a use.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
)

func runRefs(dir, out string) {
	fset := token.NewFileSet()
	main, err := parser.ParseFile(fset, filepath.Join(dir, "zeros3.go"), nil, 0)
	if err != nil {
		panic(err)
	}
	type decl struct {
		name, recv  string
		start, end  int
	}
	var decls []decl
	declIdent := map[*ast.Ident]bool{}
	for _, d := range main.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			r := ""
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				r = typeString(fd.Recv.List[0].Type)
			}
			declIdent[fd.Name] = true
			decls = append(decls, decl{fd.Name.Name, r, fset.Position(fd.Pos()).Line, fset.Position(fd.End()).Line})
		}
	}
	mainUses := map[string]int{}
	ast.Inspect(main, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && !declIdent[id] {
			mainUses[id.Name]++
		}
		return true
	})
	testUses := map[string]int{}
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	for _, f := range files {
		tf, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			panic(err)
		}
		ast.Inspect(tf, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				testUses[id.Name]++
			}
			return true
		})
	}
	sort.Slice(decls, func(i, j int) bool { return decls[i].start < decls[j].start })
	fh, _ := os.Create(out)
	defer fh.Close()
	fmt.Fprintln(fh, "name\trecv\tstart\tlines\tmain_uses\ttest_uses\tclass")
	for _, d := range decls {
		if d.name == "main" || d.name == "init" || d.name == "_" {
			continue
		}
		cls := ""
		switch {
		case mainUses[d.name] > 0:
			continue
		case testUses[d.name] > 0:
			cls = "test-only"
		default:
			cls = "unreferenced"
		}
		fmt.Fprintf(fh, "%s\t%s\t%d\t%d\t%d\t%d\t%s\n", d.name, d.recv, d.start, d.end-d.start+1, mainUses[d.name], testUses[d.name], cls)
	}
}
