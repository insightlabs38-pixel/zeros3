package main

// prodAnalyze: the static producer closure of each plan-cache kind (DF45 research copy; the engine's guard test
// carries the same algorithm). Declarations are hashed by their token streams (comments and layout excluded).
// Calls resolve with go/types: static calls exactly, interface calls by rapid type analysis over the types the
// closure converts to an interface, calls through function-typed fields or variables to every store of a function
// into them. Struct types are field-sensitive: only the fields the closure reads or writes are hashed and followed
// (every field when the closure converts the type to an interface, compares it, keys a map with it or builds it
// positionally). Cut declarations are boundaries the closure does not enter. Interfaces whose values enter from
// outside the closure (escaped) are reported, not resolved: each one is a reviewed boundary.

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

type prodClosure struct {
	Roots   []string
	Decls   []string // "name hash12", sorted
	Escaped []string // interface method sets that enter from outside, sorted
	Cut     []string // cut declarations the closure references
	Sum     [32]byte
}

type prodDecl struct {
	name   string
	node   ast.Node
	tspec  *ast.TypeSpec // struct types: hashed by used fields
	fields []*types.Var  // struct fields in order
	fnode  []*ast.Field  // field AST per field var
}

type prodFacts struct {
	objs   []types.Object // declarations referenced
	calls  []prodICall    // interface method calls
	conv   []*types.TypeName
	fcalls []types.Object // function-typed fields or package variables called through
	fields []*types.Var   // fields selected, stored or keyed
	allF   []*types.TypeName
	esc    []*types.Interface
}

type prodICall struct {
	it   *types.Interface
	name string
}

func prodAnalyze(src []byte, extraRoots map[byte][]string, cut map[string]bool) (map[byte]*prodClosure, int, error) {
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
	tokHash := func(h interface{ Write([]byte) (int, error) }, n ast.Node) {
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
	}
	byObj := map[types.Object]*prodDecl{}
	fieldOwner := map[*types.Var]*prodDecl{}
	var all, inits []*prodDecl
	var named []*types.TypeName
	recvName := func(fn *types.Func) string {
		rt := fn.Signature().Recv().Type()
		if p, ok := rt.(*types.Pointer); ok {
			rt = p.Elem()
		}
		if nt, ok := rt.(*types.Named); ok {
			return nt.Obj().Name()
		}
		return ""
	}
	for _, dd := range f.Decls {
		switch x := dd.(type) {
		case *ast.FuncDecl:
			obj := info.Defs[x.Name]
			d := &prodDecl{name: x.Name.Name, node: x}
			all = append(all, d)
			if obj == nil {
				d.name = fmt.Sprintf("init#%d", len(inits))
				inits = append(inits, d)
				continue
			}
			if x.Recv != nil {
				d.name = recvName(obj.(*types.Func)) + "." + d.name
			}
			byObj[obj] = d
		case *ast.GenDecl:
			for _, sp := range x.Specs {
				switch s := sp.(type) {
				case *ast.TypeSpec:
					d := &prodDecl{name: s.Name.Name, node: s}
					obj := info.Defs[s.Name].(*types.TypeName)
					all = append(all, d)
					byObj[obj] = d
					named = append(named, obj)
					st, ok := s.Type.(*ast.StructType)
					if !ok || s.Assign.IsValid() {
						continue
					}
					d.tspec = s
					stt := obj.Type().Underlying().(*types.Struct)
					k := 0
					for _, fl := range st.Fields.List {
						n := max(len(fl.Names), 1)
						for range n {
							v := stt.Field(k)
							k++
							d.fields = append(d.fields, v)
							d.fnode = append(d.fnode, fl)
							fieldOwner[v] = d
						}
					}
				case *ast.ValueSpec:
					var node ast.Node = s
					if x.Tok == token.CONST {
						node = x // iota and implicit repetition: the whole group
					}
					for _, n := range s.Names {
						if n.Name == "_" {
							continue
						}
						d := &prodDecl{name: n.Name, node: node}
						all = append(all, d)
						byObj[info.Defs[n]] = d
					}
				}
			}
		}
	}
	// Method names of interfaces in imported packages: the methods the standard library may call on a value the
	// closure converts to an interface.
	stdNames := map[string]bool{"Error": true}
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
	isPkgVar := func(o types.Object) bool {
		v, ok := o.(*types.Var)
		return ok && !v.IsField() && v.Parent() == pkg.Scope()
	}
	ifacesIn := func(t types.Type, out *[]*types.Interface) {
		seen := map[types.Type]bool{}
		var walk func(types.Type)
		walk = func(t types.Type) {
			if t == nil || seen[t] {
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
	namedOf := func(t types.Type) *types.TypeName {
		if t == nil {
			return nil
		}
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		if nt, ok := t.(*types.Named); ok && nt.Obj().Pkg() == pkg {
			return nt.Origin().Obj()
		}
		return nil
	}
	// Indices over the whole file: mutators of package variables, stores into fields, callers of functions.
	mut := map[types.Object][]*prodDecl{}
	fstores := map[types.Object][]*prodDecl{}
	callers := map[types.Object][]*prodDecl{}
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
		markVar := func(e ast.Expr) {
			if id := rootIdent(e); id != nil {
				if o := info.Uses[id]; o != nil && isPkgVar(o) {
					mut[o] = append(mut[o], d)
				}
			}
		}
		markField := func(e ast.Expr) {
			if se, ok := e.(*ast.SelectorExpr); ok {
				if s := info.Selections[se]; s != nil && s.Kind() == types.FieldVal {
					fstores[s.Obj()] = append(fstores[s.Obj()], d)
				}
			}
		}
		ast.Inspect(d.node, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, e := range x.Lhs {
					markVar(e)
					markField(e)
				}
			case *ast.IncDecStmt:
				markVar(x.X)
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					markVar(x.X)
					markField(x.X)
				}
			case *ast.SelectorExpr:
				if s := info.Selections[x]; s != nil && s.Kind() == types.MethodVal {
					markVar(x.X)
				}
			case *ast.CompositeLit:
				if tv, ok := info.Types[x]; ok && tv.Type != nil {
					if st, ok := tv.Type.Underlying().(*types.Struct); ok {
						for i, el := range x.Elts {
							if kv, ok := el.(*ast.KeyValueExpr); ok {
								if id, ok := kv.Key.(*ast.Ident); ok {
									if v, ok := info.Uses[id].(*types.Var); ok {
										fstores[v] = append(fstores[v], d)
									}
								}
							} else if i < st.NumFields() {
								fstores[st.Field(i)] = append(fstores[st.Field(i)], d)
							}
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
	for o, ds := range mut {
		fstores[o] = append(fstores[o], ds...)
	}
	// Facts of one declaration (a struct type has none of its own: its fields are followed as they are used).
	fcache := map[*prodDecl]*prodFacts{}
	factsOf := func(d *prodDecl) *prodFacts {
		if r, ok := fcache[d]; ok {
			return r
		}
		r := &prodFacts{}
		fcache[d] = r
		if d.tspec != nil {
			if d.tspec.TypeParams != nil {
				ast.Inspect(d.tspec.TypeParams, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok {
						if o := info.Uses[id]; o != nil && o.Pkg() == pkg {
							r.objs = append(r.objs, o)
						}
					}
					return true
				})
			}
			for _, v := range d.fields {
				if v.Embedded() { // promotion: an embedded field is always part of the type
					r.fields = append(r.fields, v)
				}
			}
			return r
		}
		toIface := func(e ast.Expr, target types.Type) {
			if target == nil || !types.IsInterface(target) {
				return
			}
			t := info.Types[e].Type
			if t == nil || types.IsInterface(t) {
				return
			}
			if tn := namedOf(t); tn != nil {
				r.conv = append(r.conv, tn)
			}
		}
		var results []*types.Tuple
		var visit func(n ast.Node) bool
		visit = func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncDecl:
				if x.Recv != nil {
					ast.Inspect(x.Recv, visit)
				}
				ast.Inspect(x.Type, visit)
				if x.Body != nil {
					results = append(results, info.Defs[x.Name].(*types.Func).Signature().Results())
					ast.Inspect(x.Body, visit)
					results = results[:len(results)-1]
				}
				return false
			case *ast.FuncLit:
				ast.Inspect(x.Type, visit)
				results = append(results, info.Types[x].Type.(*types.Signature).Results())
				ast.Inspect(x.Body, visit)
				results = results[:len(results)-1]
				return false
			case *ast.Ident:
				if o := info.Uses[x]; o != nil && o.Pkg() == pkg {
					if v, ok := o.(*types.Var); ok && v.IsField() {
						break // a composite literal key: the literal records it
					}
					r.objs = append(r.objs, o)
					if isPkgVar(o) {
						ifacesIn(o.Type(), &r.esc)
					}
				}
			case *ast.SelectorExpr:
				s := info.Selections[x]
				if s == nil {
					break
				}
				if s.Kind() == types.FieldVal {
					r.fields = append(r.fields, s.Obj().(*types.Var))
					ifacesIn(s.Obj().Type(), &r.esc)
					break
				}
				fn := s.Obj().(*types.Func)
				rt := fn.Signature().Recv().Type()
				if types.IsInterface(rt) {
					if nt, ok := rt.(*types.Named); ok && cut[nt.Obj().Name()+"."+fn.Name()] {
						break
					}
					r.calls = append(r.calls, prodICall{rt.Underlying().(*types.Interface), fn.Name()})
				} else {
					r.objs = append(r.objs, fn)
				}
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
			case *ast.BinaryExpr:
				if x.Op == token.EQL || x.Op == token.NEQ {
					for _, e := range []ast.Expr{x.X, x.Y} {
						if t := info.Types[e].Type; t != nil {
							if _, isStruct := t.Underlying().(*types.Struct); isStruct {
								if tn := namedOf(t); tn != nil {
									r.allF = append(r.allF, tn)
								}
							}
						}
					}
				}
			case *ast.MapType:
				if tn := namedOf(info.Types[x.Key].Type); tn != nil {
					r.allF = append(r.allF, tn)
				}
			case *ast.CompositeLit:
				t := info.Types[x].Type
				if t == nil {
					break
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
								if fv, ok := info.Uses[id].(*types.Var); ok {
									r.fields = append(r.fields, fv)
									toIface(v, fv.Type())
								}
							}
						} else {
							if tn := namedOf(t); tn != nil {
								r.allF = append(r.allF, tn)
							}
							if i < u.NumFields() {
								toIface(v, u.Field(i).Type())
							}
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
				if v, ok := callee.(*types.Var); ok && (v.IsField() || isPkgVar(v)) {
					r.fcalls = append(r.fcalls, v)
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
		return r
	}
	implementers := map[prodICall][]*prodDecl{}
	impl := func(c prodICall) []*prodDecl {
		if r, ok := implementers[c]; ok {
			return r
		}
		var out []*prodDecl
		for _, tn := range named {
			t := tn.Type()
			if types.IsInterface(t) {
				continue
			}
			for _, tt := range []types.Type{t, types.NewPointer(t)} {
				if types.Implements(tt, c.it) {
					if o, _, _ := types.LookupFieldOrMethod(tt, true, pkg, c.name); o != nil {
						if fn, ok := o.(*types.Func); ok {
							if d := byObj[fn.Origin()]; d != nil {
								out = append(out, d)
							}
						}
					}
					break
				}
			}
		}
		implementers[c] = out
		return out
	}
	recvOf := func(d *prodDecl) *types.TypeName {
		fd, ok := d.node.(*ast.FuncDecl)
		if !ok || fd.Recv == nil {
			return nil
		}
		return namedOf(info.Defs[fd.Name].(*types.Func).Signature().Recv().Type())
	}
	cutName := func(n string) bool {
		if cut[n] {
			return true
		}
		i := strings.IndexByte(n, '.')
		return i > 0 && cut[n[:i]+".*"]
	}
	// roots: functions calling <x>.{get,put,key,touch}('k', ...) on the plan cache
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
			if sel == nil || sel.Kind() != types.MethodVal || recvName(sel.Obj().(*types.Func)) != "rgPlanCache" {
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
	extra := map[byte][]*prodDecl{}
	for k, ns := range extraRoots {
		for _, n := range ns {
			d := byName[n]
			if d == nil {
				return nil, 0, fmt.Errorf("root %s not found", n)
			}
			if k == '*' {
				for kk := range roots {
					extra[kk] = append(extra[kk], d)
				}
			} else {
				roots[k] = append(roots[k], d)
			}
		}
	}
	closure := func(rs, ex []*prodDecl) *prodClosure {
		in := map[*prodDecl]bool{}
		used := map[*types.Var]bool{}
		allF := map[*types.TypeName]bool{}
		conv := map[*types.TypeName]bool{}
		escN := map[string]bool{}
		var esc []*types.Interface
		var calls []prodICall
		fcalls := map[types.Object]bool{}
		var q []*prodDecl
		cutRef := map[string]bool{}
		push := func(d *prodDecl, force bool) {
			if d != nil && !in[d] && !force && cutName(d.name) {
				cutRef[d.name] = true
				return
			}
			if d != nil && !in[d] {
				in[d] = true
				q = append(q, d)
			}
		}
		useField := func(v *types.Var) {
			if used[v] {
				return
			}
			used[v] = true
			o := fieldOwner[v]
			if o == nil || cutName(o.name) {
				return
			}
			push(o, false)
			for i, fv := range o.fields {
				if fv == v {
					ast.Inspect(o.fnode[i].Type, func(n ast.Node) bool {
						if id, ok := n.(*ast.Ident); ok {
							if ob := info.Uses[id]; ob != nil && ob.Pkg() == pkg {
								push(byObj[ob], false)
							}
						}
						return true
					})
				}
			}
		}
		allFields := func(tn *types.TypeName) {
			if allF[tn] {
				return
			}
			allF[tn] = true
			if d := byObj[tn]; d != nil {
				for _, v := range d.fields {
					useField(v)
				}
			}
		}
		for _, r := range rs {
			push(r, false)
			if fd, ok := r.node.(*ast.FuncDecl); ok {
				for p := range info.Defs[fd.Name].(*types.Func).Signature().Params().Variables() {
					ifacesIn(p.Type(), &esc)
					if _, ok := p.Type().Underlying().(*types.Signature); ok {
						for _, c := range callers[info.Defs[fd.Name]] {
							push(c, false)
						}
					}
				}
			}
		}
		for _, r := range ex {
			push(r, true)
		}
		for {
			for len(q) > 0 {
				d := q[len(q)-1]
				q = q[:len(q)-1]
				ft := factsOf(d)
				for _, o := range ft.objs {
					if fn, ok := o.(*types.Func); ok {
						o = fn.Origin()
					}
					push(byObj[o], false)
					if isPkgVar(o) {
						for _, m := range mut[o] {
							push(m, false)
						}
					}
				}
				for _, v := range ft.fields {
					useField(v)
				}
				for _, tn := range ft.allF {
					allFields(tn)
				}
				for _, tn := range ft.conv {
					if !conv[tn] {
						conv[tn] = true
						allFields(tn)
						if nt, ok := tn.Type().(*types.Named); ok {
							for i := range nt.NumMethods() {
								if m := nt.Method(i); m.Exported() && stdNames[m.Name()] {
									push(byObj[m], false)
								}
							}
						}
					}
				}
				esc = append(esc, ft.esc...)
				calls = append(calls, ft.calls...)
				for _, o := range ft.fcalls {
					fcalls[o] = true
				}
			}
			for _, c := range calls {
				for _, e := range esc {
					if types.Identical(e, c.it) {
						escN[types.TypeString(c.it, nil)+"."+c.name] = true
						break
					}
				}
				for _, m := range impl(c) {
					if conv[recvOf(m)] {
						push(m, false)
					}
				}
			}
			for o := range fcalls {
				for _, d := range fstores[o] {
					push(d, false)
				}
			}
			if len(q) > 0 {
				continue
			}
			for _, i := range inits {
				if in[i] {
					continue
				}
				for _, o := range factsOf(i).objs {
					if x := byObj[o]; x != nil && in[x] && isPkgVar(o) {
						push(i, true)
						break
					}
				}
			}
			if len(q) == 0 {
				break
			}
		}
		pc := &prodClosure{}
		for _, r := range rs {
			pc.Roots = append(pc.Roots, r.name)
		}
		type hd struct {
			n string
			s [32]byte
		}
		var hs []hd
		for d := range in {
			h := sha256.New()
			if d.tspec != nil {
				fmt.Fprintf(h, "type %s\x00", d.name)
				if d.tspec.TypeParams != nil {
					tokHash(h, d.tspec.TypeParams)
				}
				var last *ast.Field
				for i, v := range d.fields {
					if (used[v] || v.Embedded()) && d.fnode[i] != last {
						last = d.fnode[i]
						tokHash(h, d.fnode[i])
					}
				}
			} else {
				tokHash(h, d.node)
			}
			hs = append(hs, hd{d.name, [32]byte(h.Sum(nil))})
		}
		sort.Slice(hs, func(i, j int) bool {
			return hs[i].n < hs[j].n || hs[i].n == hs[j].n && string(hs[i].s[:]) < string(hs[j].s[:])
		})
		h := sha256.New()
		for _, x := range hs {
			pc.Decls = append(pc.Decls, fmt.Sprintf("%s %x", x.n, x.s[:6]))
			h.Write([]byte(x.n))
			h.Write(x.s[:])
		}
		for n := range escN {
			pc.Escaped = append(pc.Escaped, n)
		}
		sort.Strings(pc.Escaped)
		for n := range cutRef {
			pc.Cut = append(pc.Cut, n)
		}
		sort.Strings(pc.Cut)
		pc.Sum = [32]byte(h.Sum(nil))
		return pc
	}
	res := map[byte]*prodClosure{}
	for k, rs := range roots {
		res[k] = closure(rs, extra[k])
	}
	return res, len(all), nil
}
