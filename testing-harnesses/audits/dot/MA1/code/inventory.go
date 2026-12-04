package main

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		panic("usage: inventory source.go source-sha")
	}
	b, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	fset := token.NewFileSet()
	f, e := parser.ParseFile(fset, os.Args[1], b, parser.ParseComments)
	if e != nil {
		panic(e)
	}
	ls := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	sym := func(d ast.Decl) string {
		switch n := d.(type) {
		case *ast.FuncDecl:
			if n.Recv == nil {
				return n.Name.Name
			}
			return string(b[fset.Position(n.Recv.List[0].Type.Pos()).Offset:fset.Position(n.Recv.List[0].Type.End()).Offset]) + "." + n.Name.Name
		case *ast.GenDecl:
			if len(n.Specs) > 0 {
				switch s := n.Specs[0].(type) {
				case *ast.TypeSpec:
					return s.Name.Name
				case *ast.ValueSpec:
					if len(s.Names) > 0 {
						return s.Names[0].Name
					}
				}
			}
		}
		return "package/imports"
	}
	groupStart := 1
	count := 1
	fmt.Println("unit\tsource_sha\tpath\tstart_line\tend_line\tdeclarations\tsha256\tstatus\tfindings\tlast_recheck_sha")
	emit := func(end int) {
		first, last := "package", "EOF"
		any := false
		for _, d := range f.Decls {
			s, t := fset.Position(d.Pos()).Line, fset.Position(d.End()).Line
			if t < groupStart || s > end {
				continue
			}
			n := sym(d)
			if s < groupStart || t > end {
				n += " [block]"
			}
			if !any {
				first = n
				any = true
			}
			last = n
		}
		fmt.Printf("MA%d\t%s\tzeros3.go\t%d\t%d\t%s..%s\t%x\tUNREVIEWED\t-\t-\n", count, os.Args[2], groupStart, end, first, last, sha256.Sum256([]byte(strings.Join(ls[groupStart-1:end], "\n")+"\n")))
		count++
		groupStart = end + 1
	}
	// The first audit ends at packSink.Abort. Thereafter, pick the closest
	// declaration boundary to ~2,000 lines unless a large declaration needs blocks.
	emit(2187)
	prev := 2187
	for _, decl := range f.Decls {
		e := fset.Position(decl.End()).Line
		if e <= 2187 {
			continue
		}
		if e-groupStart+1 > 2500 && prev-groupStart+1 >= 1500 {
			emit(prev)
		}
		for e-groupStart+1 > 2500 {
			s := fset.Position(decl.Pos()).Line
			if s-groupStart+1 >= 1500 {
				emit(s - 1)
			} else {
				emit(groupStart + 1999)
			}
		}
		if e-groupStart+1 >= 1950 {
			emit(e)
		}
		prev = e
	}
	if groupStart <= len(ls) {
		emit(len(ls))
	}
}
