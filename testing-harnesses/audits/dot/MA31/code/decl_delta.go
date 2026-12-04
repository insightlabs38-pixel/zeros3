// Compare actual declarations across two immutable snapshots, not line drift.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strings"
)

type item struct {
	line, end int
	sum       [32]byte
}

func read(path string) map[string]item {
	b, e := os.ReadFile(path)
	if e != nil {
		panic(e)
	}
	fs := token.NewFileSet()
	f, e := parser.ParseFile(fs, path, b, 0)
	if e != nil {
		panic(e)
	}
	result := map[string]item{}
	for _, d := range f.Decls {
		p, q := fs.Position(d.Pos()), fs.Position(d.End())
		key := ""
		h := sha256.Sum256(bytes.TrimSpace(b[p.Offset:q.Offset]))
		switch x := d.(type) {
		case *ast.FuncDecl:
			key = x.Name.Name
			if key == "init" {
				key = fmt.Sprintf("init#%x", h[:8])
			}
			if x.Recv != nil {
				rr := x.Recv.List[0].Type
				key = string(b[fs.Position(rr.Pos()).Offset:fs.Position(rr.End()).Offset]) + "." + key
			}
		case *ast.GenDecl:
			if x.Tok == token.IMPORT {
				key = "package/imports"
				break
			}
			var names []string
			for _, sp := range x.Specs {
				switch y := sp.(type) {
				case *ast.TypeSpec:
					names = append(names, y.Name.Name)
				case *ast.ValueSpec:
					for _, n := range y.Names {
						names = append(names, n.Name)
					}
				case *ast.ImportSpec:
					names = append(names, y.Path.Value)
				}
			}
			key = x.Tok.String() + " " + strings.Join(names, ",")
		}
		if _, dup := result[key]; dup {
			key += fmt.Sprint("@", p.Line)
		}
		result[key] = item{p.Line, q.Line, h}
	}
	return result
}
func inventory(path string) {
	m := read(path)
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := m[keys[i]].line, m[keys[j]].line
		if a != b {
			return a < b
		}
		return keys[i] < keys[j]
	})
	fmt.Println("start\tend\tsymbol\tsha256")
	for _, k := range keys {
		x := m[k]
		fmt.Printf("%d\t%d\t%s\t%x\n", x.line, x.end, k, x.sum)
	}
}
func main() {
	if len(os.Args) == 2 {
		inventory(os.Args[1])
		return
	}
	if len(os.Args) != 3 {
		panic("old.go new.go")
	}
	old, cur := read(os.Args[1]), read(os.Args[2])
	seen := map[string]bool{}
	var names []string
	for _, m := range []map[string]item{old, cur} {
		for k := range m {
			if !seen[k] {
				seen[k] = true
				names = append(names, k)
			}
		}
	}
	sort.Slice(names, func(i, j int) bool {
		line := func(n string) int {
			if s, ok := cur[n]; ok {
				return s.line
			}
			return old[n].line
		}
		a, b := line(names[i]), line(names[j])
		if a != b {
			return a < b
		}
		return names[i] < names[j]
	})
	fmt.Println("status\told_start\told_end\tnew_start\tnew_end\tsymbol\told_declaration_sha256\tnew_declaration_sha256")
	for _, k := range names {
		a, aok := old[k]
		b, bok := cur[k]
		if a.sum == b.sum {
			continue
		}
		stat := "changed"
		if !aok {
			stat = "added"
		}
		if !bok {
			stat = "removed"
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%s\t%x\t%x\n", stat, a.line, a.end, b.line, b.end, k, a.sum, b.sum)
	}
}
