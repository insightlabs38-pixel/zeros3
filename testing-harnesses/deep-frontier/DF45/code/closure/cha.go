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
	"slices"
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

// cutName: a declaration named in cut, or a method of a receiver type cut as "T.*".
func cutName(cut map[string]bool, n string) bool {
	if cut[n] {
		return true
	}
	if i := strings.IndexByte(n, '.'); i > 0 {
		if cut[n[:i]+".*"] {
			if Boundary != nil {
				Boundary[n] = true
			}
			return true
		}
	}
	return false
}

var Boundary map[string]bool
var Escaped map[string]bool
var RTAOnly bool

var HubKind, WhyKind byte
var Why string
var Parent map[string]string

type icall struct {
	it   *types.Interface
	name string
}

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
	// Per-declaration facts. Dynamic dispatch (interface method calls) resolves by rapid type analysis:
	// to the methods of types the closure names, since a value of another type can only enter the closure
	// through an interface that escapes (a struct field, a package variable or a root's parameter of that
	// interface type), for which every implementer is included (class-hierarchy analysis).
	type facts struct {
		static []*prodDecl
		types  []*types.TypeName
		calls  []icall
		esc    []*types.Interface
		conv   []*types.TypeName // package types whose values the declaration converts to an interface
		fcalls []types.Object
	}
	ifacesIn := func(t types.Type, out *[]*types.Interface) {
		seen := map[types.Type]bool{}
		var walk func(types.Type)
		walk = func(t types.Type) {
			if seen[t] {
				return
			}
			seen[t] = true
			switch x := t.(type) {
			case *types.Named:
				if it, ok := x.Underlying().(*types.Interface); ok {
					*out = append(*out, it)
				}
			case *types.Interface:
				*out = append(*out, x)
			case *types.Pointer:
				walk(x.Elem())
			case *types.Slice:
				walk(x.Elem())
			case *types.Array:
				walk(x.Elem())
			case *types.Map:
				walk(x.Key())
				walk(x.Elem())
			case *types.Chan:
				walk(x.Elem())
			}
		}
		walk(t)
	}
	// function values: address-taken functions and function literals, by signature
	fvals := map[string]map[*prodDecl]bool{}
	sigKey := func(t types.Type) string {
		return types.TypeString(t.Underlying(), func(*types.Package) string { return "" })
	}
	for _, d := range all {
		called := map[*ast.Ident]bool{}
		ast.Inspect(d.node, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				switch f := c.Fun.(type) {
				case *ast.Ident:
					called[f] = true
				case *ast.SelectorExpr:
					called[f.Sel] = true
				}
			}
			return true
		})
		ast.Inspect(d.node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				k := sigKey(info.Types[x].Type)
				if fvals[k] == nil {
					fvals[k] = map[*prodDecl]bool{}
				}
				fvals[k][d] = true
			case *ast.Ident:
				if called[x] {
					return true
				}
				if fn, ok := info.Uses[x].(*types.Func); ok && fn.Pkg() == pkg {
					k := sigKey(fn.Signature())
					if fn.Signature().Recv() != nil { // method value: signature without receiver
						k = sigKey(types.NewSignatureType(nil, nil, nil, fn.Signature().Params(), fn.Signature().Results(), fn.Signature().Variadic()))
					}
					if fvals[k] == nil {
						fvals[k] = map[*prodDecl]bool{}
					}
					if t := byObj[fn.Origin()]; t != nil {
						fvals[k][t] = true
					}
				}
			}
			return true
		})
	}
	// stores of function values into struct fields (and the callers of each declared function)
	fstores := map[types.Object][]*prodDecl{}
	callers := map[types.Object][]*prodDecl{}
	for _, d := range all {
		ast.Inspect(d.node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, e := range x.Lhs {
					if se, ok := e.(*ast.SelectorExpr); ok {
						if s := info.Selections[se]; s != nil && s.Kind() == types.FieldVal {
							fstores[s.Obj()] = append(fstores[s.Obj()], d)
						}
					}
				}
			case *ast.UnaryExpr:
				if se, ok := x.X.(*ast.SelectorExpr); ok && x.Op == token.AND {
					if s := info.Selections[se]; s != nil && s.Kind() == types.FieldVal {
						fstores[s.Obj()] = append(fstores[s.Obj()], d)
					}
				}
			case *ast.CompositeLit:
				t := info.Types[x].Type
				if t == nil {
					break
				}
				if st, ok := t.Underlying().(*types.Struct); ok {
					for i, el := range x.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok {
							if id, ok := kv.Key.(*ast.Ident); ok {
								for j := range st.NumFields() {
									if st.Field(j).Name() == id.Name {
										fstores[st.Field(j)] = append(fstores[st.Field(j)], d)
									}
								}
							}
						} else if i < st.NumFields() {
							fstores[st.Field(i)] = append(fstores[st.Field(i)], d)
						}
					}
				}
			case *ast.CallExpr:
				var o types.Object
				switch fx := x.Fun.(type) {
				case *ast.Ident:
					o = info.Uses[fx]
				case *ast.SelectorExpr:
					o = info.Uses[fx.Sel]
				}
				if fn, ok := o.(*types.Func); ok {
					callers[fn.Origin()] = append(callers[fn.Origin()], d)
				}
			}
			return true
		})
	}
	// a package variable's mutators are its stores too
	for o, ds := range mut {
		fstores[o] = append(fstores[o], ds...)
	}
	fcache := map[*prodDecl]*facts{}
	factsOf := func(d *prodDecl) *facts {
		if f, ok := fcache[d]; ok {
			return f
		}
		f := &facts{}
		set := map[*prodDecl]bool{}
		addObj := func(o types.Object) {
			if o == nil || o.Pkg() != pkg {
				return
			}
			if fn, ok := o.(*types.Func); ok {
				o = fn.Origin()
			}
			if tn, ok := o.(*types.TypeName); ok {
				f.types = append(f.types, tn)
			}
			if x := byObj[o]; x != nil {
				set[x] = true
				if isPkgVar(o) {
					for _, m := range mut[o] {
						set[m] = true
					}
					ifacesIn(o.Type(), &f.esc)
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
		toIface := func(e ast.Expr, target types.Type) {
			if target == nil || !types.IsInterface(target) {
				return
			}
			t := info.Types[e].Type
			if t == nil || types.IsInterface(t) {
				return
			}
			if p, ok := t.(*types.Pointer); ok {
				t = p.Elem()
			}
			if nt, ok := t.(*types.Named); ok && nt.Obj().Pkg() == pkg {
				f.conv = append(f.conv, nt.Origin().Obj())
			}
		}
		var results []*types.Tuple
		var visit func(n ast.Node) bool
		visit = func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				if x.Body != nil {
					results = append(results, info.Defs[x.Name].(*types.Func).Signature().Results())
					ast.Inspect(x.Body, visit)
					results = results[:len(results)-1]
				}
				return false
			case *ast.FuncLit:
				results = append(results, info.Types[x].Type.(*types.Signature).Results())
				ast.Inspect(x.Body, visit)
				results = results[:len(results)-1]
				return false
			case *ast.ReturnStmt:
				if len(results) > 0 && results[len(results)-1].Len() == len(x.Results) {
					for i, e := range x.Results {
						toIface(e, results[len(results)-1].At(i).Type())
					}
				}
			case *ast.AssignStmt:
				if len(x.Lhs) == len(x.Rhs) {
					for i, e := range x.Rhs {
						toIface(e, info.Types[x.Lhs[i]].Type)
					}
				}
			case *ast.ValueSpec:
				if x.Type != nil {
					for _, e := range x.Values {
						toIface(e, info.Types[x.Type].Type)
					}
				}
			case *ast.SendStmt:
				if ch, ok := info.Types[x.Chan].Type.Underlying().(*types.Chan); ok {
					toIface(x.Value, ch.Elem())
				}
			case *ast.CompositeLit:
				t := info.Types[x].Type
				if t == nil {
					break
				}
				if p, ok := t.Underlying().(*types.Pointer); ok {
					t = p.Elem()
				}
				for i, el := range x.Elts {
					v, key := el, ast.Expr(nil)
					if kv, ok := el.(*ast.KeyValueExpr); ok {
						v, key = kv.Value, kv.Key
					}
					switch u := t.Underlying().(type) {
					case *types.Struct:
						if key != nil {
							if id, ok := key.(*ast.Ident); ok {
								for j := range u.NumFields() {
									if u.Field(j).Name() == id.Name {
										toIface(v, u.Field(j).Type())
									}
								}
							}
						} else if i < u.NumFields() {
							toIface(v, u.Field(i).Type())
						}
					case *types.Slice:
						toIface(v, u.Elem())
					case *types.Array:
						toIface(v, u.Elem())
					case *types.Map:
						toIface(v, u.Elem())
						if key != nil {
							toIface(key, u.Key())
						}
					}
				}
			case *ast.CallExpr:
				tv := info.Types[x.Fun]
				if tv.IsType() {
					if len(x.Args) == 1 {
						toIface(x.Args[0], tv.Type)
					}
					break
				}
				if sig, ok := tv.Type.(*types.Signature); ok {
					ps := sig.Params()
					for i, a := range x.Args {
						var pt types.Type
						switch {
						case sig.Variadic() && i >= ps.Len()-1:
							pt = ps.At(ps.Len() - 1).Type()
							if x.Ellipsis == token.NoPos {
								pt = pt.(*types.Slice).Elem()
							}
						case i < ps.Len():
							pt = ps.At(i).Type()
						}
						toIface(a, pt)
					}
				}
			}
			return true
		}
		ast.Inspect(d.node, visit)
		ast.Inspect(d.node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				addObj(info.Uses[x])
			case *ast.CallExpr:
				// a call through a function-typed field or variable (not a declared function or method)
				var callee types.Object
				switch fx := x.Fun.(type) {
				case *ast.Ident:
					callee = info.Uses[fx]
				case *ast.SelectorExpr:
					if s := info.Selections[fx]; s != nil && s.Kind() == types.FieldVal {
						callee = s.Obj()
					} else if s == nil {
						callee = info.Uses[fx.Sel]
					}
				}
				if v, ok := callee.(*types.Var); ok {
					if _, isSig := v.Type().Underlying().(*types.Signature); isSig && (v.IsField() || v.Parent() == pkg.Scope()) {
						f.fcalls = append(f.fcalls, v)
					}
				}
			case *ast.SelectorExpr:
				s := info.Selections[x]
				if s == nil {
					return true
				}
				if s.Kind() == types.FieldVal {
					ifacesIn(s.Obj().Type(), &f.esc)
					return true
				}
				fn := s.Obj().(*types.Func)
				recv := fn.Signature().Recv().Type()
				if nt, ok := recv.(*types.Named); ok && cut[nt.Obj().Name()+"."+fn.Name()] {
					return true
				}
				if it, ok := recv.Underlying().(*types.Interface); ok {
					f.calls = append(f.calls, icall{it, fn.Name()})
				}
			}
			return true
		})
		for x := range set {
			f.static = append(f.static, x)
		}
		fcache[d] = f
		return f
	}
	implCache := map[icall][]*prodDecl{}
	impl := func(c icall) []*prodDecl {
		if r, ok := implCache[c]; ok {
			return r
		}
		r := implementers(c.it, c.name)
		implCache[c] = r
		return r
	}
	recvOf := func(d *prodDecl) *types.TypeName {
		fd, ok := d.node.(*ast.FuncDecl)
		if !ok || fd.Recv == nil {
			return nil
		}
		rt := info.Defs[fd.Name].(*types.Func).Signature().Recv().Type()
		if p, ok := rt.(*types.Pointer); ok {
			rt = p.Elem()
		}
		return rt.(*types.Named).Obj()
	}
	closureOf := func(rs []*prodDecl, cut map[string]bool) map[*prodDecl]bool {
		in := map[*prodDecl]bool{}
		named := map[*types.TypeName]bool{}
		conv := map[*types.TypeName]bool{}
		var esc []*types.Interface
		var calls []icall
		fsigs := map[types.Object]bool{}
		var q []*prodDecl
		why := ""
		push := func(d *prodDecl) {
			if !in[d] && !cutName(cut, d.name) {
				in[d] = true
				q = append(q, d)
				if Parent != nil {
					Parent[d.name] = why
				}
			}
		}
		for _, r := range rs {
			push(r)
			if fd, ok := r.node.(*ast.FuncDecl); ok {
				for p := range info.Defs[fd.Name].(*types.Func).Signature().Params().Variables() {
					ifacesIn(p.Type(), &esc)
					if _, ok := p.Type().Underlying().(*types.Signature); ok {
						why = "caller-of-root"
						for _, c := range callers[info.Defs[fd.Name]] {
							push(c)
						}
					}
				}
			}
		}
		for {
			for len(q) > 0 {
				d := q[len(q)-1]
				q = q[:len(q)-1]
				f := factsOf(d)
				why = d.name
				for _, x := range f.static {
					push(x)
				}
				for _, t := range f.types {
					named[t] = true
				}
				for _, t := range f.conv {
					if !conv[t] {
						conv[t] = true
						for _, m := range typeMethods(t) {
							push(m)
						}
					}
				}
				esc = append(esc, f.esc...)
				calls = append(calls, f.calls...)
				for _, s := range f.fcalls {
					if !fsigs[s] && Parent != nil {
						Parent["fcall:"+s.Name()] = d.name
					}
					fsigs[s] = true
				}
			}
			// resolve dynamic calls against what the closure now names
			for _, c := range calls {
				all := slices.ContainsFunc(esc, func(e *types.Interface) bool { return types.Identical(e, c.it) })
				if all && RTAOnly {
					all = false
					if Escaped != nil {
						Escaped[types.TypeString(c.it, nil)+"."+c.name] = true
					}
				}
				why = "iface:" + c.name
				if Parent != nil {
					Parent[why] = "?"
				}
				for _, m := range impl(c) {
					if all || conv[recvOf(m)] {
						push(m)
					}
				}
			}
			for o := range fsigs {
				why = "fcall:" + o.Name()
				for _, d := range fstores[o] {
					push(d)
				}
			}
			if len(q) > 0 {
				continue
			}
			for _, i := range inits { // init functions that mutate a variable in the closure
				if in[i] {
					continue
				}
				for _, x := range factsOf(i).static {
					if _, isVar := x.node.(*ast.ValueSpec); isVar && in[x] {
						push(i)
						break
					}
				}
			}
			if len(q) == 0 {
				return in
			}
		}
	}
	edges := func(d *prodDecl) []*prodDecl { return factsOf(d).static }
	_ = edges
	if HubKind != 0 {
		base := closureOf(roots[HubKind], cut)
		type hub struct {
			n string
			r int
		}
		var hs []hub
		for d := range base {
			if _, ok := d.node.(*ast.FuncDecl); !ok || len(factsOf(d).static) < 3 {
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
		saved := Parent
		if k != WhyKind {
			Parent = nil
		}
		in := closureOf(rs, cut)
		Parent = saved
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
			pc.Decls = append(pc.Decls, d.name+" "+fmt.Sprintf("%x", d.sum[:6]))
			h.Write([]byte(d.name))
			h.Write(d.sum[:])
		}
		pc.Sum = [32]byte(h.Sum(nil))
		res[k] = pc
	}
	return res, len(all), nil
}
