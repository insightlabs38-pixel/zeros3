// pcident computes a conservative semantic identity for the ZeroS3 plan cache (F20 research tool).
//
// It type-checks the engine's single source file with go/types and walks the package-level reference
// graph from each plan-cache kind's producer roots. The closure is conservative:
//   - every package-level object a declaration names (functions, methods, types, vars, consts) is followed;
//   - a type pulls in all of its methods (stdlib code may call them through interfaces this walk cannot see);
//   - a call through an interface method pulls in every package method of that name;
//   - a package-level var pulls in every declaration that writes it (assignment, inc/dec, address taken);
//   - init functions are always included.
//
// The digest is SHA-256 over the sorted canonical text (go/printer, comments removed) of the closure's
// declarations plus the toolchain and target. Environment variables read inside the closure are listed, so
// a runtime identity can bind their values. Unknown or unparsable input is an error, never a guess.
//
// usage: pcident [-roots spec] [-v] FILE.go
// spec: kind=fn1,fn2;kind2=... where fn is Func or Type.Method (default: the DF39 plan-cache sites).
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/printer"
	"go/token"
	"go/types"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

const defaultRoots = "F=rgGraph.generate;D=rgGraph.shortlistKey,rgGraph.regionCands,rgGraph.encodeCandSet;" +
	"E=rgGraph.estimates;P=rgGraph.pairOpts,rgGraph.pairBegin,rgGraph.memOptsPar;L=rgGraph.keepOpt;" +
	"S=rgGraph.partSig;R=rgGraph.readTab;N=rgGraph.canonOpts;K=rgGraph.cdcOpt;" +
	"CACHE=rgPlanCache.key,rgPlanCache.get,rgPlanCache.put,rgPlanCacheOpen,Store.newPlanCache"

type decl struct {
	name string
	node ast.Node
	text string
	deps map[int]bool
}

func main() {
	rootsSpec := flag.String("roots", defaultRoots, "kind=fn,...;...")
	verbose := flag.Bool("v", false, "list closure members")
	cut := flag.String("cut", "", "comma-separated declarations not followed (research only)")
	self := flag.String("self", "rgPlanCacheProducers", "declaration whose text is excluded (the generated digest itself)")
	why := flag.String("why", "", "print one reference path from the F roots to this declaration")
	allMethods := flag.Bool("all-methods", false, "a type pulls in every method (most conservative)")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: pcident [-roots spec] FILE.go")
		os.Exit(2)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, flag.Arg(0), nil, parser.ParseComments)
	if err != nil {
		fail(err)
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Error: func(error) {}}
	info := &types.Info{Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	pkg, err := conf.Check("zeros3", fset, []*ast.File{f}, info)
	if err != nil {
		fail(fmt.Errorf("type check: %w", err))
	}
	// declarations and the objects they define
	var decls []*decl
	objDecl := map[types.Object]int{}
	methodsOf := map[string][]int{}  // type name -> method decl ids
	methodsNamed := map[string][]int{} // method name -> decl ids
	var inits []int
	strip := func(n ast.Node) string {
		var b bytes.Buffer
		cfg := printer.Config{Mode: printer.RawFormat}
		if err := cfg.Fprint(&b, fset, n); err != nil {
			fail(err)
		}
		return b.String()
	}
	f.Comments = nil
	for _, d := range f.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil && len(d.Recv.List) == 1 {
				tn := recvName(d.Recv.List[0].Type)
				name = tn + "." + name
				id := len(decls)
				methodsOf[tn] = append(methodsOf[tn], id)
				methodsNamed[d.Name.Name] = append(methodsNamed[d.Name.Name], id)
			}
			d.Doc = nil
			id := len(decls)
			decls = append(decls, &decl{name: name, node: d, text: strip(d)})
			if o := info.Defs[d.Name]; o != nil && d.Name.Name != "init" {
				objDecl[o] = id
			}
			if d.Recv == nil && d.Name.Name == "init" {
				inits = append(inits, id)
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			d.Doc = nil
			for _, sp := range d.Specs {
				var names []*ast.Ident
				switch sp := sp.(type) {
				case *ast.TypeSpec:
					sp.Doc, sp.Comment = nil, nil
					names = []*ast.Ident{sp.Name}
				case *ast.ValueSpec:
					sp.Doc, sp.Comment = nil, nil
					names = sp.Names
				}
				// a value spec inside a const group can depend on iota and the previous spec's
				// expression, so the whole group is one declaration
				id := len(decls)
				nm := names[0].Name
				if d.Tok == token.CONST && len(d.Specs) > 1 {
					nm = "const(" + nm + "...)"
				}
				if d.Tok == token.CONST && len(d.Specs) > 1 && sp != d.Specs[0] {
					id = objDecl[info.Defs[d.Specs[0].(*ast.ValueSpec).Names[0]]]
				} else {
					var node ast.Node = sp
					if d.Tok == token.CONST && len(d.Specs) > 1 {
						node = d
					}
					txt := d.Tok.String() + " " + strip(node)
					if nm == *self {
						txt = "SELF"
					}
					decls = append(decls, &decl{name: nm, node: node, text: txt})
				}
				for _, n := range names {
					if o := info.Defs[n]; o != nil {
						objDecl[o] = id
					}
				}
			}
		}
	}
	// writers of package-level vars
	writers := map[types.Object]map[int]bool{}
	for id, d := range decls {
		if _, ok := d.node.(*ast.FuncDecl); !ok {
			continue
		}
		ast.Inspect(d.node, func(n ast.Node) bool {
			var targets []ast.Expr
			switch n := n.(type) {
			case *ast.AssignStmt:
				targets = n.Lhs
			case *ast.IncDecStmt:
				targets = []ast.Expr{n.X}
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					targets = []ast.Expr{n.X}
				}
			}
			for _, t := range targets {
				for {
					switch x := t.(type) {
					case *ast.SelectorExpr:
						t = x.X
						continue
					case *ast.IndexExpr:
						t = x.X
						continue
					case *ast.StarExpr:
						t = x.X
						continue
					case *ast.ParenExpr:
						t = x.X
						continue
					}
					break
				}
				if idn, ok := t.(*ast.Ident); ok {
					if o, ok := info.Uses[idn].(*types.Var); ok && o.Parent() == pkg.Scope() {
						if writers[o] == nil {
							writers[o] = map[int]bool{}
						}
						writers[o][id] = true
					}
				}
			}
			return true
		})
	}
	// edges
	for _, d := range decls {
		d.deps = map[int]bool{}
		ast.Inspect(d.node, func(n ast.Node) bool {
			idn, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			o := info.Uses[idn]
			if o == nil || o.Pkg() != pkg {
				return true
			}
			switch o := o.(type) {
			case *types.Func:
				sig := o.Type().(*types.Signature)
				if sig.Recv() != nil {
					if types.IsInterface(sig.Recv().Type()) {
						for _, m := range methodsNamed[o.Name()] {
							d.deps[m] = true
						}
						return true
					}
				}
			case *types.Var:
				if o.IsField() {
					// a field is reached through its struct's type, which the selector's operand names
					return true
				}
				if o.Parent() == pkg.Scope() {
					for w := range writers[o] {
						d.deps[w] = true
					}
				}
			}
			if id, ok := objDecl[o]; ok {
				d.deps[id] = true
			}
			return true
		})
		// selections on values whose type is never named in this declaration (inferred types) still
		// reach the type through the expression's operand; add the operand's named type explicitly
		ast.Inspect(d.node, func(n ast.Node) bool {
			if se, ok := n.(*ast.SelectorExpr); ok {
				if sel := info.Selections[se]; sel != nil {
					t := sel.Recv()
					if p, ok := t.(*types.Pointer); ok {
						t = p.Elem()
					}
					if nt, ok := t.(*types.Named); ok && nt.Obj().Pkg() == pkg {
						if id, ok := objDecl[nt.Obj()]; ok {
							d.deps[id] = true
						}
					}
				}
			}
			return true
		})
	}
	// a type pulls in all its methods
	typeID := map[string]int{}
	for id, d := range decls {
		if ts, ok := d.node.(*ast.TypeSpec); ok {
			typeID[ts.Name.Name] = id
		}
	}
	// a type pulls in its methods that code outside the package could call dynamically: every method
	// whose name is a method of some interface type in an imported package (transitively), plus every
	// method if reflection can call methods by name (reflect.Value.Method/MethodByName in the package)
	dyn := map[string]bool{}
	seenPkg := map[*types.Package]bool{}
	var walk func(p *types.Package)
	walk = func(p *types.Package) {
		if seenPkg[p] {
			return
		}
		seenPkg[p] = true
		for _, n := range p.Scope().Names() {
			if tn, ok := p.Scope().Lookup(n).(*types.TypeName); ok {
				if it, ok := tn.Type().Underlying().(*types.Interface); ok {
					for i := 0; i < it.NumMethods(); i++ {
						dyn[it.Method(i).Name()] = true
					}
				}
			}
		}
		for _, q := range p.Imports() {
			walk(q)
		}
	}
	for _, q := range pkg.Imports() {
		walk(q)
	}
	dyn["Error"] = true // the universe's error interface
	reflectByName := false
	ast.Inspect(f, func(n ast.Node) bool {
		if se, ok := n.(*ast.SelectorExpr); ok && (se.Sel.Name == "MethodByName" || se.Sel.Name == "Method") {
			if sel := info.Selections[se]; sel != nil && sel.Obj().Pkg() != nil && sel.Obj().Pkg().Path() == "reflect" {
				reflectByName = true
			}
		}
		return true
	})
	if *allMethods || reflectByName {
		fmt.Fprintln(os.Stderr, "pcident: every method follows its type (reflection by name:", reflectByName, ")")
	}
	for tn, ms := range methodsOf {
		if id, ok := typeID[tn]; ok {
			for _, m := range ms {
				fd := decls[m].node.(*ast.FuncDecl)
				if *allMethods || reflectByName || dyn[fd.Name.Name] {
					decls[id].deps[m] = true
				}
			}
		}
	}
	cutSet := map[string]bool{}
	for _, c := range strings.Split(*cut, ",") {
		if c != "" {
			cutSet[c] = true
		}
	}
	byName := map[string]int{}
	for id, d := range decls {
		byName[d.name] = id
	}
	type kindOut struct {
		Kind    string   `json:"kind"`
		Roots   []string `json:"roots"`
		Decls   int      `json:"decls"`
		Lines   int      `json:"lines"`
		Digest  string   `json:"digest"`
		Env     []string `json:"env"`
		HasMain bool     `json:"has_main"`
		Members []string `json:"members,omitempty"`
	}
	out := struct {
		File       string    `json:"file"`
		Toolchain  string    `json:"toolchain"`
		Decls      int       `json:"decls"`
		Lines      int       `json:"lines"`
		Kinds      []kindOut `json:"kinds"`
		Union      kindOut   `json:"union"`
		AllDigest  string    `json:"all_digest"`
	}{File: flag.Arg(0), Toolchain: runtime.Version() + " " + runtime.GOOS + "/" + runtime.GOARCH, Decls: len(decls)}
	for _, d := range decls {
		out.Lines += strings.Count(d.text, "\n") + 1
	}
	closure := func(roots []int) map[int]bool {
		seen := map[int]bool{}
		st := append([]int{}, roots...)
		st = append(st, inits...)
		for len(st) > 0 {
			x := st[len(st)-1]
			st = st[:len(st)-1]
			if seen[x] {
				continue
			}
			seen[x] = true
			if cutSet[decls[x].name] {
				continue
			}
			for y := range decls[x].deps {
				if !seen[y] {
					st = append(st, y)
				}
			}
		}
		return seen
	}
	summarize := func(kind string, roots []string, set map[int]bool) kindOut {
		ids := make([]int, 0, len(set))
		for id := range set {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return decls[ids[i]].name+"\x00"+decls[ids[i]].text < decls[ids[j]].name+"\x00"+decls[ids[j]].text })
		h := sha256.New()
		fmt.Fprintf(h, "pcident v1\x00%s\x00", out.Toolchain)
		ko := kindOut{Kind: kind, Roots: roots, Decls: len(ids)}
		env := map[string]bool{}
		for _, id := range ids {
			d := decls[id]
			fmt.Fprintf(h, "%s\x00%d\x00%s\x00", d.name, len(d.text), d.text)
			ko.Lines += strings.Count(d.text, "\n") + 1
			if d.name == "main" {
				ko.HasMain = true
			}
			if *verbose {
				ko.Members = append(ko.Members, d.name)
			}
			ast.Inspect(d.node, func(n ast.Node) bool {
				ce, ok := n.(*ast.CallExpr)
				if !ok || len(ce.Args) == 0 {
					return true
				}
				if se, ok := ce.Fun.(*ast.SelectorExpr); ok {
					if x, ok := se.X.(*ast.Ident); ok && x.Name == "os" && (se.Sel.Name == "Getenv" || se.Sel.Name == "LookupEnv") {
						if bl, ok := ce.Args[0].(*ast.BasicLit); ok {
							s, _ := strconv.Unquote(bl.Value)
							env[s] = true
						} else {
							env["<dynamic>"] = true
						}
					}
				}
				return true
			})
		}
		for e := range env {
			ko.Env = append(ko.Env, e)
		}
		sort.Strings(ko.Env)
		ko.Digest = hex.EncodeToString(h.Sum(nil))
		return ko
	}
	if *why != "" {
		target, ok := byName[*why]
		if !ok {
			fail(fmt.Errorf("no declaration %s", *why))
		}
		prev := map[int]int{}
		var q []int
		for _, r := range []string{"rgGraph.generate"} {
			q = append(q, byName[r])
			prev[byName[r]] = -1
		}
		for _, i := range inits {
			if _, ok := prev[i]; !ok {
				q = append(q, i)
				prev[i] = -1
			}
		}
		for len(q) > 0 {
			x := q[0]
			q = q[1:]
			if x == target {
				break
			}
			ds := make([]int, 0, len(decls[x].deps))
			for y := range decls[x].deps {
				ds = append(ds, y)
			}
			sort.Ints(ds)
			for _, y := range ds {
				if _, ok := prev[y]; !ok {
					prev[y] = x
					q = append(q, y)
				}
			}
		}
		if _, ok := prev[target]; !ok {
			fmt.Println("unreachable")
			return
		}
		for x := target; x != -1; x = prev[x] {
			fmt.Println(decls[x].name)
		}
		return
	}
	union := map[int]bool{}
	var allRoots []string
	for _, ks := range strings.Split(*rootsSpec, ";") {
		kv := strings.SplitN(ks, "=", 2)
		if len(kv) != 2 {
			fail(fmt.Errorf("bad roots spec %q", ks))
		}
		var ids []int
		for _, r := range strings.Split(kv[1], ",") {
			id, ok := byName[r]
			if !ok {
				fail(fmt.Errorf("root %s not found", r))
			}
			ids = append(ids, id)
		}
		set := closure(ids)
		for id := range set {
			union[id] = true
		}
		roots := strings.Split(kv[1], ",")
		allRoots = append(allRoots, roots...)
		out.Kinds = append(out.Kinds, summarize(kv[0], roots, set))
	}
	out.Union = summarize("union", allRoots, union)
	all := map[int]bool{}
	for id := range decls {
		all[id] = true
	}
	out.AllDigest = summarize("all", nil, all).Digest
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", " ")
	enc.Encode(out)
}

func recvName(t ast.Expr) string {
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
		case *ast.IndexExpr:
			t = x.X
		case *ast.IndexListExpr:
			t = x.X
		case *ast.Ident:
			return x.Name
		default:
			return "?"
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "pcident:", err)
	os.Exit(1)
}
