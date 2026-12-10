// f27inv: type-checked structural inventory of zeros3.go (F27 audit).
// Production reachability is computed from main/init with RTA-style method
// handling: a method is live when its receiver type is live and either the
// method is referenced by selector or its name is a method of any interface
// (program or std) -- conservative for dynamic dispatch.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"regexp"
	"sort"
	"strings"
)

type decl struct {
	obj        types.Object
	name       string
	start, end int
	uses       map[types.Object]bool
	isFunc     bool
}

func main() {
	dir := flag.String("dir", ".", "package dir")
	out := flag.String("out", "inv", "out prefix")
	flag.Parse()
	fset := token.NewFileSet()
	prod, err := parser.ParseFile(fset, *dir+"/zeros3.go", nil, parser.ParseComments)
	if err != nil {
		panic(err)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Error: func(error) {}}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	pkg, err := conf.Check("main", fset, []*ast.File{prod}, info)
	if err != nil {
		fmt.Fprintln(os.Stderr, "typecheck:", err)
	}
	_ = pkg
	var decls []*decl
	byObj := map[types.Object]*decl{}
	add := func(o types.Object, name string, n ast.Node, isFunc bool) *decl {
		d := &decl{obj: o, name: name, start: fset.Position(n.Pos()).Line, end: fset.Position(n.End()).Line, uses: map[types.Object]bool{}, isFunc: isFunc}
		decls = append(decls, d)
		if o != nil {
			byObj[o] = d
		}
		return d
	}
	collect := func(d *decl, n ast.Node) {
		ast.Inspect(n, func(x ast.Node) bool {
			if id, ok := x.(*ast.Ident); ok {
				if o := info.Uses[id]; o != nil && o.Pkg() != nil && o.Pkg().Name() == "main" {
					if f, ok := o.(*types.Func); ok {
						o = f.Origin()
					}
					d.uses[o] = true
				}
			}
			return true
		})
	}
	var roots []*decl
	for _, dl := range prod.Decls {
		switch g := dl.(type) {
		case *ast.FuncDecl:
			o := info.Defs[g.Name]
			name := g.Name.Name
			if g.Recv != nil {
				t := g.Recv.List[0].Type
				if s, ok := t.(*ast.StarExpr); ok {
					t = s.X
				}
				if ix, ok := t.(*ast.IndexExpr); ok {
					t = ix.X
				}
				if ix, ok := t.(*ast.IndexListExpr); ok {
					t = ix.X
				}
				name = fmt.Sprint(t.(*ast.Ident).Name) + "." + name
			}
			d := add(o, name, g, true)
			collect(d, g)
			if g.Recv == nil && (g.Name.Name == "main" || g.Name.Name == "init") {
				roots = append(roots, d)
			}
		case *ast.GenDecl:
			for _, sp := range g.Specs {
				switch s := sp.(type) {
				case *ast.ValueSpec:
					for _, nm := range s.Names {
						o := info.Defs[nm]
						d := add(o, nm.Name, s, false)
						collect(d, s)
						// package-level var initializers run at init: they are roots if they have side effects (calls)
						if g.Tok == token.VAR && len(s.Values) > 0 {
							hasCall := false
							for _, v := range s.Values {
								ast.Inspect(v, func(x ast.Node) bool {
									if _, ok := x.(*ast.CallExpr); ok {
										hasCall = true
									}
									return true
								})
							}
							if hasCall {
								roots = append(roots, d)
							}
						}
					}
				case *ast.TypeSpec:
					o := info.Defs[s.Name]
					d := add(o, s.Name.Name, s, false)
					collect(d, s)
				}
			}
		}
	}
	// interface method names (program + every std interface reachable via types we use: approximate with a fixed set)
	ifaceNames := map[string]bool{}
	for _, d := range decls {
		if tn, ok := d.obj.(*types.TypeName); ok {
			if it, ok := tn.Type().Underlying().(*types.Interface); ok {
				for i := 0; i < it.NumMethods(); i++ {
					ifaceNames[it.Method(i).Name()] = true
				}
			}
		}
	}
	for _, n := range strings.Fields("Error String Read Write Close Seek ReadAt WriteAt ServeHTTP Len Less Swap Push Pop MarshalJSON UnmarshalJSON MarshalText UnmarshalText MarshalXML UnmarshalXML MarshalBinary UnmarshalBinary Unwrap Is As Sum Reset Size BlockSize ReadFrom WriteTo ReadByte WriteByte WriteString ReadRune Format GoString RoundTrip Next Value Name Stat ModTime Mode IsDir Sys Info Type Flush Timeout Temporary Done Err Deadline Accept Addr Write Seq Hash") {
		ifaceNames[n] = true
	}
	// methods by receiver type object
	methodsOf := map[types.Object][]*decl{}
	for _, d := range decls {
		if f, ok := d.obj.(*types.Func); ok {
			if sig := f.Type().(*types.Signature); sig.Recv() != nil {
				t := sig.Recv().Type()
				if p, ok := t.(*types.Pointer); ok {
					t = p.Elem()
				}
				if nt, ok := t.(*types.Named); ok {
					methodsOf[nt.Obj()] = append(methodsOf[nt.Obj()], d)
				}
			}
		}
	}
	// test references
	testRefs := map[string]bool{}
	ents, _ := os.ReadDir(*dir)
	idre := regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_]*`)
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), "_test.go") {
			b, _ := os.ReadFile(*dir + "/" + e.Name())
			for _, m := range idre.FindAllString(string(b), -1) {
				testRefs[m] = true
			}
		}
	}
	reach := func(extra bool) map[*decl]bool {
	live := map[*decl]bool{}
	var work []*decl
	mark := func(d *decl) {
		if d != nil && !live[d] {
			live[d] = true
			work = append(work, d)
		}
	}
	for _, r := range roots {
		mark(r)
	}
	if extra {
		for _, d := range decls {
			base := d.name
			if i := strings.LastIndex(base, "."); i >= 0 {
				base = base[i+1:]
			}
			if testRefs[base] {
				mark(d)
			}
		}
	}
	liveTypes := map[types.Object]bool{}
	for len(work) > 0 {
		d := work[len(work)-1]
		work = work[:len(work)-1]
		for o := range d.uses {
			mark(byObj[o])
			if _, ok := o.(*types.TypeName); ok && !liveTypes[o] {
				liveTypes[o] = true
				for _, m := range methodsOf[o] {
					if ifaceNames[m.obj.Name()] {
						mark(m)
					}
				}
			}
		}
	}
	return live
	}
	live := reach(false)
	tlive := reach(true)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprintln(w, "name\tkind\tstart\tend\tlines\tprodlive\ttestref\ttestlive")
	sort.Slice(decls, func(i, j int) bool { return decls[i].start < decls[j].start })
	for _, d := range decls {
		kind := "type"
		if d.isFunc {
			kind = "func"
		} else if _, ok := d.obj.(*types.Var); ok {
			kind = "var"
		} else if _, ok := d.obj.(*types.Const); ok {
			kind = "const"
		}
		base := d.name
		if i := strings.LastIndex(base, "."); i >= 0 {
			base = base[i+1:]
		}
		fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%d\t%v\t%v\t%v\n", d.name, kind, d.start, d.end, d.end-d.start+1, live[d], testRefs[base], tlive[d])
	}
	_ = out
}
