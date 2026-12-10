package main

// Static model of the single zeros3 package: every top-level declaration with a content hash and the names it
// references. References are resolved by name, not by type: a name used anywhere in a declaration (an identifier
// or a selector) depends on every top-level declaration, method or struct field of that name. That over-
// approximates (shadowing, method-name collisions), which is the safe direction for impact analysis.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type decl struct {
	Key   string   `json:"key"`  // "func F", "method T.M", "type T", "var x", "const c", "init file#n"
	Name  string   `json:"name"` // the name references use (method: M)
	Recv  string   `json:"recv,omitempty"`
	File  string   `json:"file"`
	Start int      `json:"start"`
	End   int      `json:"end"`
	Hash  string   `json:"hash"`
	Test  bool     `json:"test"` // declared in a _test.go file
	Refs  []string `json:"-"`    // referenced names (deduplicated)
	Field []string `json:"-"`    // struct field names (type decls)
	Files []string `json:"-"`    // string literals naming a file of the package directory ("zeros3.go", "go.mod")
	Sels  []string `json:"-"`    // names used as a selector (x.f) or a composite-literal key (T{f: v}): field uses
}

type pkgModel struct {
	Dir    string
	Embed  map[string][]string // var name -> //go:embed patterns (relative to Dir)
	Decls  []*decl
	byName map[string][]*decl // name -> decls (functions, methods, types, vars, consts) and struct fields' types
	byKey  map[string]*decl
	field  map[string][]*decl // field name -> type decls declaring it
}

func recvName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	t := fd.Recv.List[0].Type
	for {
		switch x := t.(type) {
		case *ast.StarExpr:
			t = x.X
			continue
		case *ast.IndexExpr:
			t = x.X
			continue
		case *ast.IndexListExpr:
			t = x.X
			continue
		case *ast.Ident:
			return x.Name
		}
		return "?"
	}
}

func nodeHash(fset *token.FileSet, n ast.Node) string {
	var b bytes.Buffer
	(&printer.Config{Mode: printer.RawFormat}).Fprint(&b, fset, n)
	s := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(s[:12])
}

func refsOf(n ast.Node) []string {
	seen := map[string]bool{}
	ast.Inspect(n, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.Ident:
			seen[v.Name] = true
		case *ast.SelectorExpr:
			seen[v.Sel.Name] = true
		}
		return true
	})
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// selsOf returns the names n uses where a struct field can be named: selectors and composite-literal keys. A field
// is reachable only that way (a positional literal names its type), so a changed field set propagates through these
// and not through every identifier that happens to share a field's name.
func selsOf(n ast.Node) []string {
	seen := map[string]bool{}
	ast.Inspect(n, func(x ast.Node) bool {
		switch v := x.(type) {
		case *ast.SelectorExpr:
			seen[v.Sel.Name] = true
		case *ast.CompositeLit:
			for _, e := range v.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if id, ok := kv.Key.(*ast.Ident); ok {
						seen[id.Name] = true
					}
				}
			}
		}
		return true
	})
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// fileLits returns the string literals in n that name a file of the package directory: code that reads its own
// source or module file as data depends on that file's bytes, not on any declaration.
func fileLits(n ast.Node, files map[string]bool) []string {
	seen := map[string]bool{}
	ast.Inspect(n, func(x ast.Node) bool {
		if bl, ok := x.(*ast.BasicLit); ok && bl.Kind == token.STRING {
			if v, err := strconv.Unquote(bl.Value); err == nil && files[filepath.Base(v)] && filepath.Base(v) == strings.TrimPrefix(v, "./") {
				seen[filepath.Base(v)] = true
			}
		}
		return true
	})
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// embedDirectives records //go:embed patterns against the var declared on the next code line. The value of such a
// var is the embedded files' bytes: a change to those files changes the var though its declaration text is equal.
func embedDirectives(src []byte, out map[string][]string) {
	lines := strings.Split(string(src), "\n")
	for i, l := range lines {
		l = strings.TrimSpace(l)
		if !strings.HasPrefix(l, "//go:embed ") {
			continue
		}
		pats := strings.Fields(strings.TrimPrefix(l, "//go:embed "))
		for j := i + 1; j < len(lines); j++ {
			n := strings.TrimSpace(lines[j])
			if n == "" || strings.HasPrefix(n, "//") {
				continue
			}
			if f := strings.Fields(n); len(f) >= 2 && f[0] == "var" {
				out[f[1]] = append(out[f[1]], pats...)
			}
			break
		}
	}
}

// loadPkg parses every .go file directly in dir (no comments: a comment-only edit changes no hash).
func loadPkg(dir string) (*pkgModel, error) {
	fset := token.NewFileSet()
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	m := &pkgModel{Dir: dir, Embed: map[string][]string{}, byName: map[string][]*decl{}, byKey: map[string]*decl{}, field: map[string][]*decl{}}
	files := map[string]bool{}
	for _, e := range ents {
		if !e.IsDir() {
			files[e.Name()] = true
		}
	}
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		if f.Name.Name != "main" {
			continue
		}
		test := strings.HasSuffix(name, "_test.go")
		if src, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
			embedDirectives(src, m.Embed)
		}
		ninit := 0
		add := func(d *decl, n ast.Node) {
			d.File, d.Test = name, test
			d.Start, d.End = fset.Position(n.Pos()).Line, fset.Position(n.End()).Line
			d.Hash = nodeHash(fset, n)
			d.Refs = refsOf(n)
			d.Sels = selsOf(n)
			d.Files = fileLits(n, files)
			if prev := m.byKey[d.Key]; prev != nil { // duplicate key (should not happen in one package): merge
				d.Key += fmt.Sprintf("@%s:%d", name, d.Start)
			}
			m.Decls = append(m.Decls, d)
			m.byKey[d.Key] = d
			m.byName[d.Name] = append(m.byName[d.Name], d)
		}
		for _, gd := range f.Decls {
			switch x := gd.(type) {
			case *ast.FuncDecl:
				r := recvName(x)
				switch {
				case r != "":
					add(&decl{Key: "method " + r + "." + x.Name.Name, Name: x.Name.Name, Recv: r}, x)
				case x.Name.Name == "init":
					ninit++
					add(&decl{Key: fmt.Sprintf("init %s#%d", name, ninit), Name: "init"}, x)
				default:
					add(&decl{Key: "func " + x.Name.Name, Name: x.Name.Name}, x)
				}
			case *ast.GenDecl:
				for _, sp := range x.Specs {
					switch s := sp.(type) {
					case *ast.TypeSpec:
						d := &decl{Key: "type " + s.Name.Name, Name: s.Name.Name}
						if st, ok := s.Type.(*ast.StructType); ok {
							for _, fl := range st.Fields.List {
								for _, n := range fl.Names {
									d.Field = append(d.Field, n.Name)
								}
							}
						}
						add(d, s)
						for _, fn := range d.Field {
							m.field[fn] = append(m.field[fn], d)
						}
					case *ast.ValueSpec:
						kind := "var"
						if x.Tok == token.CONST {
							kind = "const"
						}
						// a spec may declare several names; each name gets the whole spec (iota groups: the
						// whole GenDecl, since an earlier line's change renumbers later ones)
						var node ast.Node = s
						if kind == "const" {
							node = x
						}
						for _, n := range s.Names {
							if n.Name == "_" {
								add(&decl{Key: fmt.Sprintf("%s _@%s:%d", kind, name, fset.Position(n.Pos()).Line), Name: "_"}, node)
								continue
							}
							add(&decl{Key: kind + " " + n.Name, Name: n.Name}, node)
						}
					}
				}
			}
		}
	}
	return m, nil
}

// deps returns the declarations a declaration references by name (excluding itself).
func (m *pkgModel) deps(d *decl) []*decl {
	var out []*decl
	for _, r := range d.Refs {
		for _, t := range m.byName[r] {
			if t != d {
				out = append(out, t)
			}
		}
		for _, t := range m.field[r] { // a field selector depends on the struct type declaring it
			if t != d {
				out = append(out, t)
			}
		}
	}
	return out
}

// closure is the transitive set of declarations reachable from the roots by name references.
func (m *pkgModel) closure(roots []*decl, keep func(*decl) bool) map[*decl]bool {
	seen := map[*decl]bool{}
	stack := append([]*decl(nil), roots...)
	for len(stack) > 0 {
		d := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[d] {
			continue
		}
		seen[d] = true
		for _, t := range m.deps(d) {
			if !seen[t] && (keep == nil || keep(t)) {
				stack = append(stack, t)
			}
		}
	}
	return seen
}

// topTests lists the top-level Test*/Fuzz*/Example* functions of _test.go files.
func (m *pkgModel) topTests() []*decl {
	var out []*decl
	for _, d := range m.Decls {
		if d.Test && strings.HasPrefix(d.Key, "func ") &&
			(strings.HasPrefix(d.Name, "Test") || strings.HasPrefix(d.Name, "Fuzz") || strings.HasPrefix(d.Name, "Example")) &&
			d.Name != "TestMain" {
			out = append(out, d)
		}
	}
	return out
}
