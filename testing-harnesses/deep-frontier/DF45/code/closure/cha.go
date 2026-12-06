package main

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"sort"
	"strconv"
	"strings"
)

// prodDecl is one package-level declaration of the analyzed file.
type prodDecl struct {
	name string
	node ast.Node
	sum  [32]byte
}

var HubKind, WhyKind byte
var Why string

type prodClosure struct {
	Roots []string
	Decls []string // sorted names
	Sum   [32]byte
}

// prodClosures computes, for each plan-cache kind, the static closure of the functions that read or
// write that kind (class-hierarchy analysis over go/types), and a digest of its declarations' token
// streams. cut names declarations not followed (and not hashed).
func prodClosures(src []byte, extraRoots map[byte][]string, cut map[string]bool) (map[byte]*prodClosure, int, error) {
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "zeros3.go", src, parser.SkipObjectResolution)
	if err != nil {
		return nil, 0, err
	}
	conf := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{}, Types: map[ast.Expr]types.TypeAndValue{}}
	pkg, err := conf.Check("main", fs, []*ast.File{f}, info)
	if err != nil {
		return nil, 0, err
	}
	tf := fs.File(f.Pos())
	byObj := map[types.Object]*prodDecl{}
	var all []*prodDecl
	var inits []*prodDecl
	var named []*types.TypeName
	hash := func(n ast.Node) [32]byte {
		h := sha256.New()
		lo, hi := tf.Offset(n.Pos()), tf.Offset(n.End())
		var sc scanner.Scanner
		sc.Init(token.NewFileSet().AddFile("", -1, hi-lo), src[lo:hi], nil, 0)
		for {
			_, tok, lit := sc.Scan()
			if tok == token.EOF {
				break
			}
			if tok == token.SEMICOLON {
				lit = ""
			}
			fmt.Fprintf(h, "%d %s\x00", tok, lit)
		}
		return [32]byte(h.Sum(nil))
	}
	for _, dd := range f.Decls {
		switch x := dd.(type) {
		case *ast.FuncDecl:
			obj := info.Defs[x.Name]
			name := x.Name.Name
			if x.Recv != nil {
				fn := obj.(*types.Func)
				rt := fn.Signature().Recv().Type()
				if p, ok := rt.(*types.Pointer); ok {
					rt = p.Elem()
				}
				name = rt.(*types.Named).Obj().Name() + "." + name
			}
			d := &prodDecl{name: name, node: x, sum: hash(x)}
			all = append(all, d)
			if obj == nil { // init
				d.name = fmt.Sprintf("init@%d", len(inits))
				inits = append(inits, d)
				continue
			}
			byObj[obj] = d
		case *ast.GenDecl:
			if x.Tok == token.IMPORT {
				continue
			}
			for _, sp := range x.Specs {
				switch s := sp.(type) {
				case *ast.TypeSpec:
					d := &prodDecl{name: s.Name.Name, node: s, sum: hash(s)}
					all = append(all, d)
					obj := info.Defs[s.Name]
					byObj[obj] = d
					named = append(named, obj.(*types.TypeName))
				case *ast.ValueSpec:
					var node ast.Node = s
					if x.Tok == token.CONST {
						node = x // iota and implicit repetition: the group
					}
					for _, n := range s.Names {
						if n.Name == "_" {
							continue
						}
						d := &prodDecl{name: n.Name, node: node, sum: hash(node)}
						all = append(all, d)
						byObj[info.Defs[n]] = d
					}
				}
			}
		}
	}
	// Method names of interfaces the standard library may call on a package value.
	stdNames := map[string]bool{}
	for _, im := range pkg.Imports() {
		sc := im.Scope()
		for _, n := range sc.Names() {
			if tn, ok := sc.Lookup(n).(*types.TypeName); ok {
				if it, ok := tn.Type().Underlying().(*types.Interface); ok {
					for i := range it.NumMethods() {
						stdNames[it.Method(i).Name()] = true
					}
				}
			}
		}
	}
	stdNames["Error"] = true
	// mutators of package variables
	mut := map[types.Object][]*prodDecl{}
	isPkgVar := func(o types.Object) bool {
		v, ok := o.(*types.Var)
		return ok && !v.IsField() && v.Parent() == pkg.Scope()
	}
	rootIdent := func(e ast.Expr) *ast.Ident {
		for {
			switch x := e.(type) {
			case *ast.Ident:
				return x
			case *ast.SelectorExpr:
				e = x.X
			case *ast.IndexExpr:
				e = x.X
			case *ast.StarExpr:
				e = x.X
			case *ast.ParenExpr:
				e = x.X
			default:
				return nil
			}
		}
	}
	for _, d := range all {
		fd, ok := d.node.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		mark := func(e ast.Expr) {
			if id := rootIdent(e); id != nil {
				if o := info.Uses[id]; o != nil && isPkgVar(o) {
					mut[o] = append(mut[o], d)
				}
			}
		}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, e := range x.Lhs {
					mark(e)
				}
			case *ast.IncDecStmt:
				mark(x.X)
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					mark(x.X)
				}
			case *ast.SelectorExpr: // a method call through a variable may mutate it
				if s := info.Selections[x]; s != nil && s.Kind() == types.MethodVal {
					mark(x.X)
				}
			}
			return true
		})
	}
	// roots: functions calling <x>.pc.{get,put,key,touch}('k', ...)
	roots := map[byte][]*prodDecl{}
	for _, d := range all {
		fd, ok := d.node.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		seen := map[byte]bool{}
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			c, ok := n.(*ast.CallExpr)
			if !ok || len(c.Args) == 0 {
				return true
			}
			s, ok := c.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			sel := info.Selections[s]
			if sel == nil || !strings.HasSuffix(types.TypeString(sel.Recv(), nil), "rgPlanCache") {
				return true
			}
			if bl, ok := c.Args[0].(*ast.BasicLit); ok && bl.Kind == token.CHAR {
				ch, _, _, _ := strconv.UnquoteChar(bl.Value[1:len(bl.Value)-1], '\'')
				if !seen[byte(ch)] {
					seen[byte(ch)] = true
					roots[byte(ch)] = append(roots[byte(ch)], d)
				}
			}
			return true
		})
	}
	byName := map[string]*prodDecl{}
	for _, d := range all {
		byName[d.name] = d
	}
	for k, ns := range extraRoots {
		for _, n := range ns {
			if d := byName[n]; d != nil {
				roots[k] = append(roots[k], d)
			} else {
				return nil, 0, fmt.Errorf("root %s not found", n)
			}
		}
	}
	// method lookup for CHA
	implementers := func(iface *types.Interface, name string) []*prodDecl {
		var out []*prodDecl
		for _, tn := range named {
			t := tn.Type()
			if _, isIface := t.Underlying().(*types.Interface); isIface {
				continue
			}
			for _, tt := range []types.Type{t, types.NewPointer(t)} {
				if types.Implements(tt, iface) {
					o, _, _ := types.LookupFieldOrMethod(tt, true, pkg, name)
					if fn, ok := o.(*types.Func); ok {
						if d := byObj[fn.Origin()]; d != nil {
							out = append(out, d)
						}
					}
					break
				}
			}
		}
		return out
	}
	typeMethods := func(tn *types.TypeName) []*prodDecl { // exported methods the stdlib may call
		var out []*prodDecl
		nt, ok := tn.Type().(*types.Named)
		if !ok {
			return nil
		}
		for i := range nt.NumMethods() {
			m := nt.Method(i)
			if m.Exported() && stdNames[m.Name()] {
				if d := byObj[m]; d != nil {
					out = append(out, d)
				}
			}
		}
		return out
	}
	refs := map[*prodDecl][]*prodDecl{}
	edges := func(d *prodDecl) []*prodDecl {
		if r, ok := refs[d]; ok {
			return r
		}
		set := map[*prodDecl]bool{}
		addObj := func(o types.Object) {
			if o == nil || o.Pkg() != pkg {
				return
			}
			if fn, ok := o.(*types.Func); ok {
				o = fn.Origin()
			}
			if x := byObj[o]; x != nil {
				set[x] = true
				if tn, ok := o.(*types.TypeName); ok {
					for _, m := range typeMethods(tn) {
						set[m] = true
					}
				}
				if isPkgVar(o) {
					for _, m := range mut[o] {
						set[m] = true
					}
				}
			}
		}
		if fd, ok := d.node.(*ast.FuncDecl); ok && fd.Recv != nil {
			fn := info.Defs[fd.Name].(*types.Func)
			rt := fn.Signature().Recv().Type()
			if p, ok := rt.(*types.Pointer); ok {
				rt = p.Elem()
			}
			addObj(rt.(*types.Named).Obj())
		}
		ast.Inspect(d.node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				addObj(info.Uses[x])
			case *ast.SelectorExpr:
				if s := info.Selections[x]; s != nil && (s.Kind() == types.MethodVal || s.Kind() == types.MethodExpr) {
					fn := s.Obj().(*types.Func)
					recv := fn.Signature().Recv().Type()
					if nt, ok := recv.(*types.Named); ok && cut[nt.Obj().Name()+"."+fn.Name()] {
						return true
					}
					if it, ok := recv.Underlying().(*types.Interface); ok {
						for _, m := range implementers(it, fn.Name()) {
							set[m] = true
						}
					}
				}
			}
			return true
		})
		var out []*prodDecl
		for x := range set {
			out = append(out, x)
		}
		refs[d] = out
		return out
	}
	closureOf := func(rs []*prodDecl, cut map[string]bool) map[*prodDecl]bool {
		in := map[*prodDecl]bool{}
		var q []*prodDecl
		push := func(d *prodDecl) {
			if !in[d] && !cut[d.name] {
				in[d] = true
				q = append(q, d)
			}
		}
		for _, r := range rs {
			push(r)
		}
		for len(q) > 0 {
			d := q[len(q)-1]
			q = q[:len(q)-1]
			for _, x := range edges(d) {
				push(x)
			}
		}
		return in
	}
	if Why != "" {
		par := map[*prodDecl]*prodDecl{}
		var q []*prodDecl
		for _, r := range roots[WhyKind] {
			par[r] = r
			q = append(q, r)
		}
		for len(q) > 0 {
			d := q[0]
			q = q[1:]
			if d.name == Why {
				for x := d; ; x = par[x] {
					fmt.Println("why", x.name)
					if par[x] == x {
						break
					}
				}
				break
			}
			for _, x := range edges(d) {
				if _, ok := par[x]; !ok && !cut[x.name] {
					par[x] = d
					q = append(q, x)
				}
			}
		}
	}
	if HubKind != 0 {
		base := closureOf(roots[HubKind], cut)
		type hub struct {
			n string
			r int
		}
		var hs []hub
		for d := range base {
			if _, ok := d.node.(*ast.FuncDecl); !ok || len(edges(d)) < 3 {
				continue
			}
			c2 := map[string]bool{d.name: true}
			for k := range cut {
				c2[k] = true
			}
			hs = append(hs, hub{d.name, len(base) - len(closureOf(roots[HubKind], c2))})
		}
		sort.Slice(hs, func(i, j int) bool { return hs[i].r > hs[j].r })
		for _, h := range hs[:min(40, len(hs))] {
			fmt.Printf("hub %s -%d\n", h.n, h.r)
		}
	}
	res := map[byte]*prodClosure{}
	for k, rs := range roots {
		in := map[*prodDecl]bool{}
		var q []*prodDecl
		push := func(d *prodDecl) {
			if !in[d] && !cut[d.name] {
				in[d] = true
				q = append(q, d)
			}
		}
		for _, r := range rs {
			push(r)
		}
		for len(q) > 0 {
			d := q[len(q)-1]
			q = q[:len(q)-1]
			for _, x := range edges(d) {
				push(x)
			}
			if len(q) == 0 { // init functions that mutate a variable in the closure
				for _, i := range inits {
					if !in[i] {
						for _, x := range edges(i) {
							if in[x] {
								if _, isVar := x.node.(*ast.ValueSpec); isVar {
									push(i)
									break
								}
							}
						}
					}
				}
			}
		}
		pc := &prodClosure{}
		for _, r := range rs {
			pc.Roots = append(pc.Roots, r.name)
		}
		var ds []*prodDecl
		for d := range in {
			ds = append(ds, d)
		}
		sort.Slice(ds, func(i, j int) bool { return ds[i].name < ds[j].name })
		h := sha256.New()
		for _, d := range ds {
			pc.Decls = append(pc.Decls, d.name)
			h.Write([]byte(d.name))
			h.Write(d.sum[:])
		}
		pc.Sum = [32]byte(h.Sum(nil))
		res[k] = pc
	}
	return res, len(all), nil
}
