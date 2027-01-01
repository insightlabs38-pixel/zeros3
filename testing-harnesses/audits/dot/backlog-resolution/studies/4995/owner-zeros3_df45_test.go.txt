package main

// DF45: the plan-cache producer identity guard. df45Analyze computes, for each plan-cache kind, the static
// closure of the functions that read or write that kind (roots: every caller of rgPlanCache.get/put/key/touch
// with that kind's letter) and a digest of its declarations' token streams (comments and layout excluded).
// Calls resolve with go/types: static calls exactly; interface calls by rapid type analysis over the types the
// closure converts to an interface; calls through a function-typed field or variable to every function that
// stores into it; a root's function-typed parameter to every caller of the root. Struct types are hashed by the
// fields the closure uses (all of them once it converts, compares, keys a map with or builds the type
// positionally). Declared boundaries (df45Cut) are not entered; an interface whose values enter the closure
// from outside (a field, a package variable, a root parameter) is reported, and a kind is trusted only when all
// of its escapes are reviewed (df45Reviewed). A kind that reads another kind's entries binds its digest too.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/scanner"
	"go/token"
	"go/types"
	"maps"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// df45Cut: declarations the producer closures do not enter, each with its contract.
var df45Cut = map[string]string{
	"Store.*":             "store state (stored or not, where, at what price now) re-read by every use; content reads below",
	"authCtx.*":           "content read: retained bodies by SHA-256",
	"authBody.ReadAt":     "content read: a retained body's bytes",
	"authMigrator.load":   "content read: the bytes of the manifest's content",
	"authMigrator.source": "content read: the bytes of the manifest's content",
	"rgGraph.source":      "content read: a reader of the manifest's content",
	"rgGraph.spend":       "work budget: decides whether to compute; an unfinished result is not cached",
	"rgProducerSums":      "the generated table itself",
	"rgSourceVerified":    "trust gate (DF50): whether the table describes this binary's compiled source; selects producer or executable identity, never an entry's content",
}

// df45Roots: declarations every kind's closure includes (key construction).
var df45Roots = []string{"Store.newPlanCache"}

// df45Reviewed: interface methods whose values may enter a producer closure from outside.
var df45Reviewed = map[string]string{
	"interface{Deadline() (deadline time.Time, ok bool); Done() <-chan struct{}; Err() error; Value(key any) any}.Err": "cancellation: a canceled computation is not cached",
	"interface{ReadAt(p []byte, off int64) (n int, err error)}.ReadAt":                                                 "content read: rgGraph.source readers",
}

// df45ProducerSums computes the table rgProducerSums must hold for src.
func df45ProducerSums(src []byte) (map[byte]string, map[byte]*df45Closure, error) {
	cut := map[string]bool{}
	for k := range df45Cut {
		cut[k] = true
	}
	res, _, err := df45Analyze(src, map[byte][]string{'*': df45Roots}, cut)
	if err != nil {
		return nil, nil, err
	}
	// kind X reads kind Y's entries when its closure holds a root of Y
	deps := map[byte]map[byte]bool{}
	for x, cx := range res {
		deps[x] = map[byte]bool{x: true}
		in := map[string]bool{}
		for _, d := range cx.Decls {
			in[d[:strings.IndexByte(d, ' ')]] = true
		}
		for y, cy := range res {
			for _, r := range cy.Roots {
				if in[r] {
					deps[x][y] = true
				}
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for x := range deps {
			for y := range deps[x] {
				for z := range deps[y] {
					if !deps[x][z] {
						deps[x][z], changed = true, true
					}
				}
			}
		}
	}
	out := map[byte]string{}
	for x := range res {
		h := sha256.New()
		ok := true
		for _, y := range slices.Sorted(func(yield func(byte) bool) {
			for y := range deps[x] {
				if !yield(y) {
					return
				}
			}
		}) {
			for _, e := range res[y].Escaped {
				if df45Reviewed[e] == "" {
					ok = false
				}
			}
			fmt.Fprintf(h, "%c %x\n", y, res[y].Sum)
		}
		if ok {
			out[x] = hex.EncodeToString(h.Sum(nil))
		} else {
			out[x] = ""
		}
	}
	return out, res, nil
}

func df45Table(sums map[byte]string) []byte {
	var b bytes.Buffer
	b.WriteString("var rgProducerSums = map[byte]string{\n")
	for _, k := range slices.Sorted(func(yield func(byte) bool) {
		for k := range sums {
			if !yield(k) {
				return
			}
		}
	}) {
		fmt.Fprintf(&b, "\t'%c': %q,\n", k, sums[k])
	}
	b.WriteString("}\n")
	return b.Bytes()
}

// TestDF45ProducerIdentity: rgProducerSums is exactly what the producer closures of zeros3.go give.
// ZEROS3_PRODUCER_UPDATE=1 rewrites the table instead (then rebuild: the test binary still holds the old one).
func TestDF45ProducerIdentity(t *testing.T) {
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		t.Fatal(err)
	}
	sums, res, err := df45ProducerSums(src)
	if err != nil {
		t.Fatal(err)
	}
	for k, c := range res {
		t.Logf("%c: %d declarations, digest %.16s, escapes %v", k, len(c.Decls), sums[k], c.Escaped)
	}
	want := df45Table(sums)
	const begin, end = "// BEGIN rgProducerSums\n", "\n// END rgProducerSums"
	i, j := bytes.Index(src, []byte(begin)), bytes.Index(src, []byte(end))
	if i < 0 || j < i {
		t.Fatal("rgProducerSums markers not found")
	}
	cur := src[i+len(begin) : j]
	// DF50: the source digest the binary checks its embedded source against.
	d := rgSourceDigest(src)
	wantSrc := []byte(fmt.Sprintf("const rgProducerSource = %q\n", hex.EncodeToString(d[:])))
	const sbegin, send = "// BEGIN rgProducerSource\n", "\n// END rgProducerSource"
	si, sj := bytes.Index(src, []byte(sbegin)), bytes.Index(src, []byte(send))
	if si < 0 || sj < si {
		t.Fatal("rgProducerSource markers not found")
	}
	curSrc := src[si+len(sbegin) : sj]
	if os.Getenv("ZEROS3_PRODUCER_UPDATE") == "1" {
		out := src
		if !bytes.Equal(curSrc, wantSrc) {
			out = append(append(append([]byte{}, out[:si+len(sbegin)]...), wantSrc...), out[sj:]...)
		}
		if !bytes.Equal(cur, want) {
			i, j = bytes.Index(out, []byte(begin)), bytes.Index(out, []byte(end))
			out = append(append(append([]byte{}, out[:i+len(begin)]...), want...), out[j:]...)
		}
		if !bytes.Equal(out, src) {
			if err := os.WriteFile("zeros3.go", out, 0o644); err != nil {
				t.Fatal(err)
			}
			t.Logf("rgProducerSums / rgProducerSource rewritten")
		}
		return
	}
	if !bytes.Equal(cur, want) {
		t.Fatalf("rgProducerSums is stale: a plan-cache producer changed. Rerun with ZEROS3_PRODUCER_UPDATE=1.\nwant:\n%s", want)
	}
	if !bytes.Equal(curSrc, wantSrc) {
		t.Fatalf("rgProducerSource is stale: zeros3.go's code changed since the table was generated. Rerun with ZEROS3_PRODUCER_UPDATE=1.")
	}
	if rgProducerSource != hex.EncodeToString(d[:]) || !rgSourceVerified() {
		t.Fatalf("compiled rgProducerSource %q does not verify the embedded source (rebuild after the update)", rgProducerSource)
	}
	// the compiled table is the source's
	for k, v := range sums {
		if rgProducerSums[k] != v {
			t.Fatalf("compiled rgProducerSums[%c] = %q, source %q", k, rgProducerSums[k], v)
		}
	}
}

type df45Closure struct {
	Roots   []string
	Decls   []string // "name hash12", sorted
	Escaped []string // interface method sets that enter from outside, sorted
	Cut     []string // cut declarations the closure references
	Sum     [32]byte
}

type df45Decl struct {
	name   string
	node   ast.Node
	tspec  *ast.TypeSpec // struct types: hashed by used fields
	fields []*types.Var  // struct fields in order
	fnode  []*ast.Field  // field AST per field var
}

type df45Facts struct {
	objs   []types.Object // declarations referenced
	calls  []df45ICall    // interface method calls
	conv   []*types.TypeName
	fcalls []types.Object // function-typed fields or package variables called through
	fields []*types.Var   // fields selected, stored or keyed
	allF   []*types.TypeName
	esc    []*types.Interface
}

type df45ICall struct {
	it   *types.Interface
	name string
}

func df45Analyze(src []byte, extraRoots map[byte][]string, cut map[string]bool) (map[byte]*df45Closure, int, error) {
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
	byObj := map[types.Object]*df45Decl{}
	fieldOwner := map[*types.Var]*df45Decl{}
	var all, inits []*df45Decl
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
			d := &df45Decl{name: x.Name.Name, node: x}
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
					d := &df45Decl{name: s.Name.Name, node: s}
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
						d := &df45Decl{name: n.Name, node: node}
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
	mut := map[types.Object][]*df45Decl{}
	fstores := map[types.Object][]*df45Decl{}
	callers := map[types.Object][]*df45Decl{}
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
	fcache := map[*df45Decl]*df45Facts{}
	factsOf := func(d *df45Decl) *df45Facts {
		if r, ok := fcache[d]; ok {
			return r
		}
		r := &df45Facts{}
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
					r.calls = append(r.calls, df45ICall{rt.Underlying().(*types.Interface), fn.Name()})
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
	implementers := map[df45ICall][]*df45Decl{}
	impl := func(c df45ICall) []*df45Decl {
		if r, ok := implementers[c]; ok {
			return r
		}
		var out []*df45Decl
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
	recvOf := func(d *df45Decl) *types.TypeName {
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
	roots := map[byte][]*df45Decl{}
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
			switch s.Sel.Name { // path: an existence probe, which schedules work but neither builds nor reads an entry
			case "get", "put", "key", "touch":
			default:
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
	byName := map[string]*df45Decl{}
	for _, d := range all {
		byName[d.name] = d
	}
	extra := map[byte][]*df45Decl{}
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
	closure := func(rs, ex []*df45Decl) *df45Closure {
		in := map[*df45Decl]bool{}
		used := map[*types.Var]bool{}
		allF := map[*types.TypeName]bool{}
		conv := map[*types.TypeName]bool{}
		escN := map[string]bool{}
		var esc []*types.Interface
		var calls []df45ICall
		fcalls := map[types.Object]bool{}
		var q []*df45Decl
		cutRef := map[string]bool{}
		push := func(d *df45Decl, force bool) {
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
		pc := &df45Closure{}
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
	res := map[byte]*df45Closure{}
	for k, rs := range roots {
		res[k] = closure(rs, extra[k])
	}
	return res, len(all), nil
}

var df45Sem = make(chan struct{}, 3)

// df45Variant applies edit to zeros3.go's source and returns a function that waits for the producer sums of the
// result (variants are analyzed concurrently).
func df45Variant(t *testing.T, src []byte, edit func(string) string) func() map[byte]string {
	t.Helper()
	out := edit(string(src))
	if out == string(src) {
		t.Fatal("variant edit did not apply")
	}
	var sums map[byte]string
	var err error
	done := make(chan struct{})
	go func() {
		defer close(done)
		df45Sem <- struct{}{} // each analysis holds ~300 MB
		defer func() { <-df45Sem }()
		sums, _, err = df45ProducerSums([]byte(out))
	}()
	return func() map[byte]string {
		<-done
		if err != nil {
			t.Fatal(err)
		}
		return sums
	}
}

// df45InBody inserts stmt at the start of the body of the function whose declaration line starts with decl.
func df45InBody(decl, stmt string) func(string) string {
	return func(s string) string {
		i := strings.Index(s, "\n"+decl)
		if i < 0 {
			return s
		}
		j := i + strings.Index(s[i:], "{\n") + 2
		return s[:j] + stmt + "\n" + s[j:]
	}
}

// TestDF45ProducerMutations: the identity keeps what cannot change an entry and moves with what can. Doc-only
// and unrelated edits keep every sum; an edit inside a producer moves that kind (and the kinds that read it)
// only; a new path for values from outside the closure makes the kind untrusted.
func TestDF45ProducerMutations(t *testing.T) {
	if testing.Short() {
		t.Skip("type-checks zeros3.go once per variant")
	}
	src, err := os.ReadFile("zeros3.go")
	if err != nil {
		t.Fatal(err)
	}
	baseF := df45Variant(t, src, func(s string) string { return s + "\n" }) // a trailing newline: no token change
	hook := func(s string) string {
		s = strings.Replace(s, "\nfunc xdEncodeOpsPol(", "\nvar df45Hook func() int\n\nfunc df45Set() { df45Hook = func() int { return 4545 } }\n\nfunc xdEncodeOpsPol(", 1)
		return df45InBody("func xdEncodeOpsPol(", "\tif df45Hook != nil {\n\t\t_ = df45Hook()\n\t}")(s)
	}
	checks := []struct {
		name  string
		got   func() map[byte]string
		moved string
	}{
		{"comment", df45Variant(t, src, df45InBody("func xdEncodeOpsPol(", "\t// DF45 doc-only variant: no token changes")), ""},
		{"unrelated", df45Variant(t, src, df45InBody("func runServe(", "\t_ = \"df45 unrelated\"")), ""},
		{"struct field", df45Variant(t, src, func(s string) string {
			return strings.Replace(s, "\ntype rgGraph struct {\n", "\ntype rgGraph struct {\n\tdf45Unused int\n", 1)
		}), ""},
		{"encoder", df45Variant(t, src, df45InBody("func xdEncodeOpsPol(", "\t_ = \"df45 producer\"")), "OP"},
		{"read table", df45Variant(t, src, df45InBody("func (g *rgGraph) readTab(", "\t_ = \"df45 producer\"")), "RS"},
		{"key construction", df45Variant(t, src, df45InBody("func (s *Store) newPlanCache(", "\t_ = \"df45 key\"")), "CDEHJOPRS"},
		// a function-typed variable the encoder calls: whoever assigns it joins the closure
		{"hook", df45Variant(t, src, hook), "OP"},
	}
	moved := df45Variant(t, src, func(s string) string { return strings.Replace(hook(s), "return 4545 }", "return 4546 }", 1) })
	// an interface value from a package variable is unreviewed: the kind falls back to the executable identity
	esc := df45Variant(t, src, func(s string) string {
		s = strings.Replace(s, "\nfunc xdEncodeOpsPol(", "\nvar df45W io.Writer\n\nfunc xdEncodeOpsPol(", 1)
		return df45InBody("func xdEncodeOpsPol(", "\tif df45W != nil {\n\t\tdf45W.Write(nil)\n\t}")(s)
	})
	base := baseF()
	for _, c := range checks {
		got := c.got()
		for k, v := range base {
			if strings.IndexByte(c.moved, k) >= 0 {
				if got[k] == v && v != "" {
					t.Errorf("%s: kind %c kept its identity", c.name, k)
				}
			} else if got[k] != v {
				t.Errorf("%s: kind %c moved (%q -> %q)", c.name, k, v, got[k])
			}
		}
	}
	hooked, m := checks[6].got(), moved()
	if m['P'] == hooked['P'] || m['R'] != hooked['R'] {
		t.Errorf("an edit to a function stored into a producer's hook: P %q -> %q, R %q -> %q", hooked['P'], m['P'], hooked['R'], m['R'])
	}
	if e := esc(); e['P'] != "" || e['O'] != "" || e['R'] != base['R'] {
		t.Errorf("unreviewed escape: P %q O %q R %q", e['P'], e['O'], e['R'])
	}
}

// df45SetExe makes rgExecSum report another executable for the rest of the test.
func df45SetExe(t *testing.T, k int) {
	orig := rgExecSum
	t.Cleanup(func() { rgExecSum = orig })
	rgExecSum = func() ([32]byte, error) { return sha256.Sum256(fmt.Append(nil, "df45 executable ", k)), nil }
}

// TestDF45UpgradeKeepsProducerKinds: a new executable whose producers did not change reuses the delta options,
// shortlists and estimates of the old one; features (no reviewed closure) are recomputed. The graph is the
// cache-off graph. ZEROS3_PLAN_CACHE_IDENTITY=exe restores the executable identity (control).
func TestDF45UpgradeKeepsProducerKinds(t *testing.T) {
	l := df24Lab(t)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	df45SetExe(t, 0)
	if g := df24Graph(t, l.s, OptimizePolicy{}); g.pc.st.OptionMisses == 0 || df24Sig(g) != want {
		t.Fatalf("cold pass: %+v", g.pc.st)
	}
	df45SetExe(t, 1)
	g := df24Graph(t, l.s, OptimizePolicy{})
	st := g.pc.st
	if st.OptionHits == 0 || st.OptionMisses != 0 || st.ShortlistMisses != 0 || st.EstimateMisses != 0 || st.FeatureHits != 0 || st.FeatureMisses == 0 {
		t.Fatalf("upgraded pass: %+v", st)
	}
	if df24Sig(g) != want {
		t.Fatal("upgraded pass built another graph than cache-off")
	}
	t.Setenv("ZEROS3_PLAN_CACHE_IDENTITY", "exe")
	df45SetExe(t, 2)
	if g := df24Graph(t, l.s, OptimizePolicy{}); g.pc.st.OptionHits != 0 || g.pc.st.ShortlistHits != 0 || df24Sig(g) != want {
		t.Fatalf("executable identity control reused entries: %+v", g.pc.st)
	}
}

// TestDF45ProducerChangeInvalidates: a changed producer digest (here P/O) makes exactly that kind miss.
func TestDF45ProducerChangeInvalidates(t *testing.T) {
	l := df24Lab(t)
	want := df24Sig(df24Graph(t, l.s, df24NoCache(OptimizePolicy{})))
	df24Graph(t, l.s, OptimizePolicy{})
	orig := rgProducerSums
	t.Cleanup(func() { rgProducerSums = orig })
	rgProducerSums = maps.Clone(orig)
	rgProducerSums['P'], rgProducerSums['O'] = "df45 changed encoder", "df45 changed encoder"
	g := df24Graph(t, l.s, OptimizePolicy{})
	if st := g.pc.st; st.OptionHits != 0 || st.OptionMisses == 0 || st.ShortlistMisses != 0 || st.ShortlistHits == 0 {
		t.Fatalf("changed producer: %+v", st)
	}
	if df24Sig(g) != want {
		t.Fatal("graph differs from cache-off")
	}
}

// TestDF45ModifiedBuildFallsBack: a binary built from a modified checkout keeps the executable identity for
// every kind, so another such executable reuses nothing.
func TestDF45ModifiedBuildFallsBack(t *testing.T) {
	l := df24Lab(t)
	orig := rgBuildIdent
	t.Cleanup(func() { rgBuildIdent = orig })
	rgBuildIdent = func() (string, bool) { return "df45 modified build", false }
	df45SetExe(t, 0)
	df24Graph(t, l.s, OptimizePolicy{})
	df45SetExe(t, 1)
	if g := df24Graph(t, l.s, OptimizePolicy{}); g.pc.st.OptionHits != 0 || g.pc.st.ShortlistHits != 0 || g.pc.st.FeatureHits != 0 {
		t.Fatalf("modified build reused entries across executables: %+v", g.pc.st)
	}
}

// TestDF45PolicyDefaults: a policy field at its zero value does not enter a key; a set one does.
func TestDF45PolicyDefaults(t *testing.T) {
	a := rgNonZeroJSON([]byte(`{"A":0,"B":false,"C":"","D":null,"E":[],"F":{},"G":1,"H":"x","I":0.0}`))
	if string(a) != `{"G":1,"H":"x"}` {
		t.Fatalf("normalized %s", a)
	}
	// integers beyond float64 precision stay distinct
	if x, y := rgNonZeroJSON([]byte(`{"A":9007199254740993}`)), rgNonZeroJSON([]byte(`{"A":9007199254740992}`)); bytes.Equal(x, y) {
		t.Fatalf("large integers collapsed: %s", x)
	}
	l := df24Lab(t)
	k := func(p OptimizePolicy) [32]byte { return l.s.newPlanCache(df24Policy(p).norm()).params['P'] }
	if k(OptimizePolicy{}) == k(OptimizePolicy{Locality: []int{0, 64}}) {
		t.Fatal("a policy field did not change the key")
	}
	p := OptimizePolicy{}
	p.noResidual = true
	if k(OptimizePolicy{}) == k(p) {
		t.Fatal("an internal switch did not change the key")
	}
}

// TestDF45ValueAdmission: with the budget full, a new entry displaces unused entries of a lower rank that were
// there before the pass (least recently used first), never its own rank or one the pass used; when the lower
// ranks cannot free enough it is refused and nothing is displaced. ZEROS3_PLAN_CACHE_EVICT=refuse is the DF28
// rule (control).
func TestDF45ValueAdmission(t *testing.T) {
	dir := t.TempDir()
	open := func() *rgPlanCache {
		return &rgPlanCache{dir: filepath.Join(dir, rgPlanCacheDir), budget: 64 << 10, start: time.Now(), used: map[string]bool{}}
	}
	payload := func(i int) []byte { // incompressible: one 4 KiB-rounded block pair per entry
		b := make([]byte, 6000)
		r := rand.New(rand.NewPCG(uint64(i), 45))
		for k := range b {
			b[k] = byte(r.Uint32())
		}
		return b
	}
	key := func(kind byte, i int) [32]byte { return sha256.Sum256(fmt.Append(nil, kind, i)) }
	c := open()
	for i := range 8 { // 8 entries x 8 KiB fill the 64 KiB budget
		c.put('D', key('D', i), payload(i))
	}
	c.finish(false)
	if c.st.Written != 8 || c.st.Skipped != 0 {
		t.Fatalf("fill: %+v", c.st)
	}
	time.Sleep(10 * time.Millisecond)
	c = open()
	if c.get('D', key('D', 0)) == nil { // used by this pass: never displaced
		t.Fatal("entry missing")
	}
	for i := range 3 {
		c.put('P', key('P', i), payload(100+i))
	}
	if c.st.Written != 3 || c.st.Evicted != 3 {
		t.Fatalf("P entries did not displace unused D entries: %+v", c.st)
	}
	if c.get('D', key('D', 0)) == nil || c.get('D', key('D', 1)) != nil {
		t.Fatal("displaced the used entry, or kept the least recently used one")
	}
	c.put('D', key('D', 50), payload(50)) // same rank: refused
	if c.st.Skipped != 1 {
		t.Fatalf("an equal rank displaced: %+v", c.st)
	}
	c.finish(false)
	// a pass that needs more than the lower ranks hold displaces nothing
	time.Sleep(10 * time.Millisecond)
	c = open()
	big := slices.Concat(payload(300), payload(301), payload(302), payload(303), payload(304), payload(305), payload(306), payload(307), payload(308), payload(309), payload(310), payload(311))
	c.put('S', key('S', 0), big)
	if c.st.Written != 0 || c.st.Evicted != 0 {
		t.Fatalf("an entry that cannot fit displaced others: %+v", c.st)
	}
	// control: refuse when full
	rgPlanCacheRefuse = true
	t.Cleanup(func() { rgPlanCacheRefuse = false })
	for i := range 16 {
		c.put('S', key('S', 1+i), payload(200+i))
	}
	if c.st.Skipped < 8 || c.st.Evicted != 0 {
		t.Fatalf("refuse control displaced: %+v", c.st)
	}
}
