package main

// Change-aware selection. The coverage map (covmap) records, per top-level test, the production declarations its
// processes executed (a -cover build; child processes, the zeros3 CLI included, write to the same directory).
// impact compares two source trees declaration by declaration and selects every test that executed a changed
// production declaration, every test whose own test code reaches a changed test declaration, and, failing closed,
// every test the map does not cover, every test that builds its own binary from source, and all tests when a
// change cannot be bounded (an init function, a package-level initializer that calls code, go.mod, test data).

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type covMap struct {
	Source string              `json:"source"` // sha256 of zeros3.go the map was built from
	Tests  map[string][]string `json:"tests"`  // test -> executed production decl keys
	Failed []string            `json:"failed"` // tests whose coverage process did not pass (not reusable)
}

// cmdCovmap reads a ZEROS3_COVROOT tree (one directory per process group, RUN naming its -test.run) and writes
// the per-test map. A directory whose RUN names several tests (a batch) gives each of them the union.
func cmdCovmap(args []string) {
	fs := flag.NewFlagSet("covmap", flag.ExitOnError)
	root := fs.String("root", ".", "package directory the coverage binary was built from")
	cov := fs.String("cov", "", "ZEROS3_COVROOT directory")
	failed := fs.String("failed", "", "file of tests whose coverage run did not pass")
	out := fs.String("out", "", "output JSON")
	fs.Parse(args)
	m, err := loadPkg(*root)
	if err != nil {
		die("%v", err)
	}
	idx := newLineIndex(m)
	cm := covMap{Source: fileSHA(filepath.Join(*root, "zeros3.go")), Tests: map[string][]string{}}
	ents, err := os.ReadDir(*cov)
	if err != nil {
		die("%v", err)
	}
	for _, e := range ents {
		dir := filepath.Join(*cov, e.Name())
		rb, err := os.ReadFile(filepath.Join(dir, "RUN"))
		if err != nil {
			continue
		}
		names := namesOfRun(strings.TrimSpace(string(rb)))
		if names == nil {
			fmt.Fprintf(os.Stderr, "f26q: %s: unattributable run %q\n", dir, rb)
			continue
		}
		keys, err := executedDecls(dir, idx)
		if err != nil {
			die("%s: %v", dir, err)
		}
		for _, n := range names {
			cm.Tests[n] = mergeSorted(cm.Tests[n], keys)
		}
	}
	if *failed != "" {
		cm.Failed = readLines(*failed)
	}
	writeJSON(*out, cm)
	fmt.Fprintf(os.Stderr, "f26q: covmap: %d tests\n", len(cm.Tests))
}

func mergeSorted(a, b []string) []string {
	set := map[string]bool{}
	for _, x := range a {
		set[x] = true
	}
	for _, x := range b {
		set[x] = true
	}
	out := make([]string, 0, len(set))
	for x := range set {
		out = append(out, x)
	}
	sort.Strings(out)
	return out
}

type lineIndex map[string][]*decl // file -> production function/method decls sorted by start line

func newLineIndex(m *pkgModel) lineIndex {
	idx := lineIndex{}
	for _, d := range m.Decls {
		if d.Test {
			continue
		}
		idx[d.File] = append(idx[d.File], d)
	}
	for f := range idx {
		sort.Slice(idx[f], func(i, j int) bool { return idx[f][i].Start < idx[f][j].Start })
	}
	return idx
}

func (ix lineIndex) at(file string, line int) *decl {
	ds := ix[file]
	i := sort.Search(len(ds), func(i int) bool { return ds[i].Start > line }) - 1
	for ; i >= 0; i-- { // innermost enclosing (decls do not nest at top level, but var specs can share lines)
		if ds[i].Start <= line && line <= ds[i].End {
			return ds[i]
		}
		if ds[i].End < line {
			break
		}
	}
	return nil
}

func executedDecls(dir string, ix lineIndex) ([]string, error) {
	tmp, err := os.CreateTemp("", "f26cov*.txt")
	if err != nil {
		return nil, err
	}
	tmp.Close()
	defer os.Remove(tmp.Name())
	if out, err := exec.Command("go", "tool", "covdata", "textfmt", "-i", dir, "-o", tmp.Name()).CombinedOutput(); err != nil {
		if bytes.Contains(out, []byte("no applicable files")) {
			return nil, nil
		}
		return nil, fmt.Errorf("covdata: %v %s", err, out)
	}
	f, err := os.Open(tmp.Name())
	if err != nil {
		return nil, err
	}
	defer f.Close()
	set := map[string]bool{}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	for sc.Scan() {
		// zeros3/zeros3.go:123.45,130.2 3 1
		l := sc.Text()
		if strings.HasPrefix(l, "mode:") {
			continue
		}
		sp := strings.LastIndexByte(l, ' ')
		if sp < 0 || l[sp+1:] == "0" {
			continue
		}
		colon := strings.LastIndexByte(l[:sp], ':')
		if colon < 0 {
			continue
		}
		file := filepath.Base(l[:colon])
		rng := l[colon+1:]
		dot := strings.IndexByte(rng, '.')
		line, err := strconv.Atoi(rng[:dot])
		if err != nil {
			continue
		}
		if d := ix.at(file, line); d != nil {
			set[d.Key] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, sc.Err()
}

func fileSHA(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}

// callingInit reports package-level var declarations whose initializer calls something: their change can alter
// state every test starts from, so it is not bounded by references.
func callingInit(root string) map[string]bool {
	out := map[string]bool{}
	fset := token.NewFileSet()
	ents, _ := os.ReadDir(root)
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(root, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, gd := range f.Decls {
			g, ok := gd.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, sp := range g.Specs {
				vs := sp.(*ast.ValueSpec)
				calls := false
				for _, v := range vs.Values {
					ast.Inspect(v, func(n ast.Node) bool {
						if c, ok := n.(*ast.CallExpr); ok {
							if _, isLit := c.Fun.(*ast.FuncLit); !isLit {
								calls = true
							}
						}
						_, isLit := n.(*ast.FuncLit)
						return !isLit // code inside a function literal runs only when called
					})
				}
				if calls {
					for _, n := range vs.Names {
						out["var "+n.Name] = true
					}
				}
			}
		}
	}
	return out
}

type impactResult struct {
	Base, Head      string         `json:"-"`
	Changed         []string       `json:"changed"`             // changed/added/removed decl keys
	ImpactedProd    []string       `json:"impacted_prod"`       // production decls whose behaviour may differ
	ImpactedTestDec []string       `json:"impacted_test"`       // test decls whose behaviour may differ
	All             string         `json:"all,omitempty"`       // reason every test is selected
	Selected        int            `json:"selected"`            // of Candidates
	Candidates      int            `json:"candidates"`          // tests in head
	Why             map[string]int `json:"why"`                 // reason -> count (first reason per test)
	SelectedNames   []string       `json:"selected_names"`      // the selection
	Unselected      []string       `json:"reused,omitempty"`    // tests whose base evidence carries over
	Invariant       []string       `json:"invariant,omitempty"` // changed keys dropped as a regenerated identity pair (-invariant)
}

func cmdImpact(args []string) {
	fs := flag.NewFlagSet("impact", flag.ExitOnError)
	base := fs.String("base", "", "package directory at the qualified commit")
	head := fs.String("head", "", "package directory at the commit to qualify")
	cmf := fs.String("covmap", "", "coverage map built at base")
	testsF := fs.String("tests", "", "file of every top-level test in head (the incumbent selection)")
	opaqueF := fs.String("opaque", "", "file of tests whose processes the map cannot see (selected on any production change)")
	extra := fs.String("nongo", "", "comma-separated non-Go paths changed between base and head (relative to the package)")
	out := fs.String("out", "", "selected test names")
	js := fs.String("json", "", "summary JSON")
	inv := fs.String("invariant", "", "post-holdout option (off by default): comma-separated declaration keys generated as one\n"+
		"identity pair that the regeneration gate keeps equal (e.g. var rgEmbeddedSource,const rgProducerSource). When all\n"+
		"of them changed, production code reading them is not impacted; tests whose own code names them still are.\n"+
		"The caller asserts the regeneration step ran and its identity test passed at base and head")
	lab := fs.String("label-literals", "", "post-holdout option (off by default): comma-separated declaration keys whose\n"+
		"file-name string literals label data and never read the file (e.g. func rgSourceDigest names a token.FileSet entry)")
	fs.Parse(args)
	invariantKeys, labelOnly = splitNonEmpty(*inv), map[string]bool{}
	for _, k := range splitNonEmpty(*lab) {
		labelOnly[k] = true
	}
	r := impact(*base, *head, *cmf, readLines(*testsF), optLines(*opaqueF), splitNonEmpty(*extra))
	if *out != "" {
		writeLines(*out, r.SelectedNames)
	}
	writeJSON(*js, r)
}

func optLines(p string) []string {
	if p == "" {
		return nil
	}
	return readLines(p)
}

func splitNonEmpty(s string) []string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.TrimSpace(x); x != "" {
			out = append(out, x)
		}
	}
	return out
}

// invariantKeys: see the -invariant flag. Empty (the frozen, pre-registered behaviour) unless set.
var invariantKeys []string

// labelOnly: see the -label-literals flag. Empty unless set.
var labelOnly map[string]bool

func impact(baseDir, headDir, covFile string, tests, opaque []string, nongo []string) *impactResult {
	bm, err := loadPkg(baseDir)
	if err != nil {
		die("base: %v", err)
	}
	hm, err := loadPkg(headDir)
	if err != nil {
		die("head: %v", err)
	}
	var cm covMap
	if covFile != "" {
		b, err := os.ReadFile(covFile)
		if err != nil {
			die("%v", err)
		}
		if err := json.Unmarshal(b, &cm); err != nil {
			die("%v", err)
		}
	}
	r := &impactResult{Why: map[string]int{}, Candidates: len(tests)}
	changed := map[string]bool{} // keys
	for k, d := range hm.byKey {
		if o := bm.byKey[k]; o == nil || o.Hash != d.Hash {
			changed[k] = true
		}
	}
	for k := range bm.byKey {
		if hm.byKey[k] == nil {
			changed[k] = true
		}
	}
	// files of the package directory whose bytes differ (read as data by code naming them, or embedded)
	changedFiles := map[string]bool{}
	for _, dir := range []string{baseDir, headDir} {
		ents, _ := os.ReadDir(dir)
		for _, e := range ents {
			if !e.IsDir() && fileSHA(filepath.Join(baseDir, e.Name())) != fileSHA(filepath.Join(headDir, e.Name())) {
				changedFiles[e.Name()] = true
			}
		}
	}
	// an embedded var changes with its files
	for _, mdl := range []*pkgModel{bm, hm} {
		for v, pats := range mdl.Embed {
			for _, pat := range pats {
				hb, _ := filepath.Glob(filepath.Join(headDir, pat))
				bb, _ := filepath.Glob(filepath.Join(baseDir, pat))
				hit := len(hb) != len(bb)
				for _, f := range append(hb, bb...) {
					if changedFiles[filepath.Base(f)] {
						hit = true
					}
				}
				if hit && mdl.byKey["var "+v] != nil {
					changed["var "+v] = true
				}
			}
		}
	}
	invNames := map[string]bool{} // names of a dropped identity pair: still selected through test code
	if len(invariantKeys) > 0 {
		all := true
		for _, k := range invariantKeys {
			all = all && changed[k]
		}
		if all {
			for _, k := range invariantKeys {
				delete(changed, k)
				if d, _ := hm.byKey[k]; d != nil {
					invNames[d.Name] = true
				}
				r.Invariant = append(r.Invariant, k)
			}
		}
	}
	for k := range changed {
		r.Changed = append(r.Changed, k)
	}
	sort.Strings(r.Changed)
	for _, p := range nongo {
		if !strings.HasSuffix(p, "_test.go") && !strings.HasSuffix(p, ".go") {
			r.All = "non-Go input changed: " + p
		}
	}
	callB, callH := callingInit(baseDir), callingInit(headDir)
	prodChanged := false
	impProd := map[string]bool{}
	impTest := map[*decl]bool{}
	declOf := func(k string) (*decl, bool) {
		if d := hm.byKey[k]; d != nil {
			return d, true
		}
		return bm.byKey[k], false
	}
	// names whose change propagates to their referencers (non-function declarations and added methods)
	propNames := map[string]bool{}  // identifiers: types, vars, consts, receivers of added/removed methods
	propFields := map[string]bool{} // field names of changed struct types: matched only as selectors and literal keys
	propTestNames := map[string]bool{}
	for k := range changed {
		d, _ := declOf(k)
		switch {
		case strings.HasPrefix(k, "init "):
			if !d.Test || true {
				r.All = "init function changed: " + k
			}
		case callB[k] || callH[k]:
			r.All = "package-level initializer that calls code changed: " + k
		}
		if d.Test {
			// a changed test declaration: tests reaching it (by test-code closure) are impacted
			if hd := hm.byKey[k]; hd != nil {
				impTest[hd] = true
			}
			if !strings.HasPrefix(k, "func ") && !strings.HasPrefix(k, "method ") {
				propTestNames[d.Name] = true
			}
			if strings.HasPrefix(k, "method ") {
				propTestNames[d.Recv] = true
			}
			continue
		}
		prodChanged = true
		switch {
		case strings.HasPrefix(k, "func "), strings.HasPrefix(k, "method "):
			impProd[k] = true
			if strings.HasPrefix(k, "method ") && (bm.byKey[k] == nil || hm.byKey[k] == nil) {
				// an added or removed method can change interface satisfaction and dynamic dispatch on its type
				propNames[d.Recv] = true
			}
		default:
			propNames[d.Name] = true
			for _, f := range d.Field {
				propFields[f] = true
			}
			if o := bm.byKey[k]; o != nil {
				for _, f := range o.Field {
					propFields[f] = true
				}
			}
		}
	}
	// referencers of a changed non-function declaration behave differently too, and so does code that names a
	// changed file of the package directory (reads its own source as data)
	for _, mdl := range []*pkgModel{hm} {
		for _, d := range mdl.Decls {
			hit := false
			for _, f := range d.Files {
				if labelOnly[d.Key] {
					break
				}
				if changedFiles[f] {
					hit = true
				}
			}
			for _, n := range d.Refs {
				if propNames[n] || (d.Test && propTestNames[n]) {
					hit = true
					break
				}
			}
			for _, n := range d.Sels {
				if propFields[n] {
					hit = true
				}
			}
			if !hit {
				continue
			}
			if d.Test {
				impTest[d] = true
			} else {
				impProd[d.Key] = true
				// a changed type's methods: their receivers' layout or method set changed
			}
		}
	}
	for k := range impProd {
		r.ImpactedProd = append(r.ImpactedProd, k)
	}
	sort.Strings(r.ImpactedProd)
	for d := range impTest {
		r.ImpactedTestDec = append(r.ImpactedTestDec, d.Key)
	}
	sort.Strings(r.ImpactedTestDec)
	// a production declaration referenced from test code directly (a test calling a changed function) is also
	// impacted through the test code even when coverage misses it (e.g. a constant folded at compile time)
	opq := map[string]bool{}
	for _, t := range opaque {
		opq[t] = true
	}
	failed := map[string]bool{}
	for _, t := range cm.Failed {
		failed[t] = true
	}
	testDecl := map[string]*decl{}
	for _, d := range hm.topTests() {
		testDecl[d.Name] = d
	}
	for _, t := range tests {
		why := ""
		td := testDecl[t]
		switch {
		case r.All != "":
			why = "unbounded change"
		case td == nil:
			why = "test not found in source (fail closed)"
		case bm.byKey[td.Key] == nil:
			why = "new test"
		case failed[t]:
			why = "coverage run did not pass"
		}
		if why == "" && len(invNames) > 0 {
			if refsChanged(hm.closure([]*decl{td}, func(d *decl) bool { return d.Test }), invNames, nil) {
				why = "test code names a regenerated identity"
			}
		}
		if why == "" && len(impTest) > 0 {
			c := hm.closure([]*decl{td}, func(d *decl) bool { return d.Test })
			for d := range c {
				if impTest[d] {
					why = "test code changed"
					break
				}
				if !d.Test {
					continue
				}
			}
			// test code referencing an impacted production declaration by name (constants, types)
			if why == "" && refsChanged(c, propNames, propFields) {
				why = "test code references a changed declaration"
			}
		} else if why == "" && len(propNames)+len(propFields) > 0 {
			c := hm.closure([]*decl{td}, func(d *decl) bool { return d.Test })
			if refsChanged(c, propNames, propFields) {
				why = "test code references a changed declaration"
			}
		}
		if why == "" && prodChanged {
			ex, ok := cm.Tests[t]
			switch {
			case opq[t]:
				why = "opaque process (own build)"
			case !ok:
				why = "not in coverage map"
			default:
				for _, k := range ex {
					if impProd[k] {
						why = "executed changed production code"
						break
					}
				}
			}
		}
		if why != "" {
			r.SelectedNames = append(r.SelectedNames, t)
			r.Why[why]++
		} else {
			r.Unselected = append(r.Unselected, t)
		}
	}
	r.Selected = len(r.SelectedNames)
	return r
}

// refsChanged reports whether any declaration of c names a changed identifier, or uses a changed field name as a
// selector or literal key.
func refsChanged(c map[*decl]bool, names, fields map[string]bool) bool {
	for d := range c {
		for _, n := range d.Refs {
			if names[n] {
				return true
			}
		}
		for _, n := range d.Sels {
			if fields[n] {
				return true
			}
		}
	}
	return false
}
