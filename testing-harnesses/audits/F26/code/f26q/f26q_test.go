package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
)

func writePkg(t *testing.T, files map[string]string) string {
	t.Helper()
	d := t.TempDir()
	for n, s := range files {
		if err := os.WriteFile(filepath.Join(d, n), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return d
}

const toyProd = `package main

type Store struct{ n int; mode string }

const Limit = 10

var table = map[string]int{"a": 1}

func (s *Store) Put(x int) { if x < Limit { s.n += x } }
func (s *Store) Get() int  { return s.n }
func helperA() int         { return table["a"] }
func unused()              {}
func main()                {}
`

const toyTest = `package main

import "testing"

func put(s *Store, x int) { s.Put(x) }

func TestPut(t *testing.T)    { s := &Store{}; put(s, 3); if s.Get() != 3 { t.Fatal() } }
func TestGet(t *testing.T)    { s := &Store{}; _ = s.Get() }
func TestHelper(t *testing.T) { if helperA() != 1 { t.Fatal() } }
func TestLimit(t *testing.T)  { if Limit != 10 { t.Fatal() } }
`

// covmap as a fixed table: which production declarations each test executed
func toyCov(t *testing.T) string {
	cm := covMap{Tests: map[string][]string{
		"TestPut":    {"method Store.Get", "method Store.Put"},
		"TestGet":    {"method Store.Get"},
		"TestHelper": {"func helperA"},
		"TestLimit":  {},
	}}
	p := filepath.Join(t.TempDir(), "cov.json")
	b, _ := json.Marshal(cm)
	os.WriteFile(p, b, 0o644)
	return p
}

var toyTests = []string{"TestGet", "TestHelper", "TestLimit", "TestPut"}

func sel(t *testing.T, prod, test string, opaque []string, nongo ...string) *impactResult {
	t.Helper()
	base := writePkg(t, map[string]string{"zeros3.go": toyProd, "z_test.go": toyTest})
	head := writePkg(t, map[string]string{"zeros3.go": prod, "z_test.go": test})
	return impact(base, head, toyCov(t), toyTests, opaque, nongo)
}

func names(r *impactResult) []string {
	s := append([]string{}, r.SelectedNames...)
	sort.Strings(s)
	return s
}

func TestImpactSelection(t *testing.T) {
	cases := []struct {
		name       string
		prod, test string
		opaque     []string
		nongo      []string
		want       []string
	}{
		{"no change", toyProd, toyTest, nil, nil, nil},
		{"comment only", strings.Replace(toyProd, "func unused()", "// a note\nfunc unused()", 1), toyTest, nil, nil, nil},
		{"changed method body: only tests that executed it", strings.Replace(toyProd, "s.n += x", "s.n += x + 0", 1), toyTest, nil, nil, []string{"TestPut"}},
		{"changed unexecuted function: nothing", strings.Replace(toyProd, "func unused()              {}", "func unused() { _ = 1 }", 1), toyTest, nil, nil, nil},
		{"changed constant: executors of referencers and tests naming it", strings.Replace(toyProd, "Limit = 10", "Limit = 11", 1), toyTest, nil, nil, []string{"TestLimit", "TestPut"}},
		{"changed var initializer", strings.Replace(toyProd, `"a": 1`, `"a": 2`, 1), toyTest, nil, nil, []string{"TestHelper"}},
		{"changed struct field: users of the type and its fields", strings.Replace(toyProd, "mode string", "mode []byte", 1), toyTest, nil, nil, []string{"TestGet", "TestPut"}},
		{"added method: dispatch on the type may change", toyProd + "func (s *Store) String() string { return \"\" }\n", toyTest, nil, nil, []string{"TestGet", "TestPut"}},
		{"init added: everything", toyProd + "func init() {}\n", toyTest, nil, nil, toyTests},
		{"initializer that calls code: everything", strings.Replace(toyProd, `var table = map[string]int{"a": 1}`, `var table = mk()
func mk() map[string]int { return map[string]int{"a": 1} }`, 1), toyTest, nil, nil, toyTests},
		{"test helper changed: its callers", toyProd, strings.Replace(toyTest, "s.Put(x)", "s.Put(x); s.Put(0)", 1), nil, nil, []string{"TestPut"}},
		{"new test", toyProd, toyTest + "func TestNew(t *testing.T) {}\n", nil, nil, nil}, // not in -tests: candidates come from the list
		{"opaque test on production change", strings.Replace(toyProd, "return s.n", "return s.n + 0", 1), toyTest, []string{"TestHelper"}, nil, []string{"TestGet", "TestHelper", "TestPut"}},
		{"opaque test, test-only change", toyProd, strings.Replace(toyTest, "s.Put(x)", "s.Put(x); s.Put(0)", 1), []string{"TestHelper"}, nil, []string{"TestPut"}},
		{"non-Go input: everything", toyProd, toyTest, nil, []string{"testdata/x.bin"}, toyTests},
	}
	for _, c := range cases {
		r := sel(t, c.prod, c.test, c.opaque, c.nongo...)
		if got := names(r); !reflect.DeepEqual(got, append([]string(nil), c.want...)) && !(len(got) == 0 && len(c.want) == 0) {
			t.Errorf("%s: selected %v, want %v (changed %v, impacted %v, why %v)", c.name, got, c.want, r.Changed, r.ImpactedProd, r.Why)
		}
	}
}

func TestImpactNewTestAndUncovered(t *testing.T) {
	base := writePkg(t, map[string]string{"zeros3.go": toyProd, "z_test.go": toyTest})
	head := writePkg(t, map[string]string{"zeros3.go": strings.Replace(toyProd, "return s.n", "return s.n + 0", 1),
		"z_test.go": toyTest + "func TestNew(t *testing.T) {}\nfunc TestGone(t *testing.T) {}\n"})
	cm := covMap{Tests: map[string][]string{"TestPut": {"method Store.Put"}, "TestGone": {}}}
	p := filepath.Join(t.TempDir(), "cov.json")
	b, _ := json.Marshal(cm)
	os.WriteFile(p, b, 0o644)
	r := impact(base, head, p, []string{"TestGet", "TestNew", "TestPut", "TestMissing"}, nil, nil)
	want := []string{"TestGet", "TestMissing", "TestNew"} // TestGet: not in map; TestNew: new; TestMissing: not in source
	if got := names(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("selected %v, want %v (why %v)", got, want, r.Why)
	}
}

func TestNamesOfRun(t *testing.T) {
	if got := namesOfRun("^(TestA|TestB)$"); !reflect.DeepEqual(got, []string{"TestA", "TestB"}) {
		t.Fatal(got)
	}
	for _, bad := range []string{"", "TestA", "^(TestA.*)$", "^(A|B)"} {
		if namesOfRun(bad) != nil {
			t.Fatalf("%q attributed", bad)
		}
	}
}

func TestPartitionDeterministicAndComplete(t *testing.T) {
	costs := map[string]costRec{"A": {S: 10, CPU: 9}, "B": {S: 4, CPU: 4}, "C": {S: 3, CPU: 1}, "D": {S: 1, CPU: 1}}
	tests := []string{"D", "C", "B", "A", "E"}
	s1, unk := partition(tests, costs, 2)
	s2, _ := partition([]string{"A", "B", "C", "D", "E"}, costs, 2)
	if !reflect.DeepEqual(s1, s2) {
		t.Fatalf("partition depends on input order")
	}
	if !reflect.DeepEqual(unk, []string{"E"}) {
		t.Fatalf("unknown %v", unk)
	}
	var all []string
	for _, s := range s1 {
		all = append(all, s.Names...)
	}
	sort.Strings(all)
	if !reflect.DeepEqual(all, []string{"A", "B", "C", "D", "E"}) {
		t.Fatalf("partition lost or duplicated tests: %v", all)
	}
	if len(s1[0].Names) == 0 || len(s1[1].Names) == 0 {
		t.Fatalf("empty shard: %+v", s1)
	}
}

// receipt and aggregate through the binary, on synthetic evidence
var (
	selfOnce sync.Once
	selfBin  string
	selfErr  string
)

// f26q runs the command built from this package's current source, once per test process (a binary kept
// across runs would test stale code).
func f26q(t *testing.T, args ...string) (string, int) {
	t.Helper()
	selfOnce.Do(func() {
		d, err := os.MkdirTemp("", "f26q-selftest")
		if err != nil {
			selfErr = err.Error()
			return
		}
		selfBin = filepath.Join(d, "f26q")
		if out, err := exec.Command("go", "build", "-o", selfBin, ".").CombinedOutput(); err != nil {
			selfErr = string(out)
		}
	})
	if selfErr != "" {
		t.Fatalf("%s", selfErr)
	}
	bin := selfBin
	out, err := exec.Command(bin, args...).CombinedOutput()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	}
	return string(out), code
}

type evRes struct {
	Test     string `json:"test"`
	Status   string `json:"status"`
	Complete bool   `json:"complete"`
	SkipRule string `json:"skip_rule,omitempty"`
}

func writeEv(t *testing.T, dir, name string, strict bool, src string, exit int, res []evRes) string {
	ev := map[string]any{"schema": "t1run-v5", "mode": "normal", "strict": strict, "go_version": "go1.27.0", "source_hash": src,
		"fixture_hash": "f", "inputs_hash": "i", "identity_env": []string{"GOGC"}, "identity": "m1", "scratch_fs": "ext4",
		"exit": exit, "results": res}
	b, _ := json.Marshal(ev)
	p := filepath.Join(dir, name)
	os.WriteFile(p, b, 0o644)
	return p
}

func TestReceiptsAndAggregate(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "tests.txt"), []byte("A\nB\nC\nD\n"), 0o644)
	os.WriteFile(filepath.Join(d, "costs.json"), []byte(`{"A":{"s":10,"cpu":10},"B":{"s":5,"cpu":5},"C":{"s":4,"cpu":4},"D":{"s":1,"cpu":1}}`), 0o644)
	if out, code := f26q(t, "plan", "-tests", filepath.Join(d, "tests.txt"), "-costs", filepath.Join(d, "costs.json"), "-shards", "2", "-source", "S", "-out", d); code != 0 {
		t.Fatal(out)
	}
	var p shardPlan
	b, _ := os.ReadFile(filepath.Join(d, "plan.json"))
	json.Unmarshal(b, &p)
	evFor := func(i int, strict bool, src string, exit int, status string) string {
		var res []evRes
		for _, n := range p.Shards[i].Names {
			res = append(res, evRes{n, status, status == "pass", ""})
		}
		return writeEv(t, d, "ev"+strings.Repeat("x", i)+src+status+".json", strict, src, exit, res)
	}
	plan := filepath.Join(d, "plan.json")
	rc := func(i int, ev string) (string, int) {
		return f26q(t, "receipt", "-plan", plan, "-shard", string(rune('0'+i)), "-evidence", ev, "-out", filepath.Join(d, "r"+string(rune('0'+i))+".json"))
	}
	// refusals: not strict, failing, wrong test set
	if out, code := rc(0, evFor(0, false, "S", 0, "pass")); code == 0 {
		t.Fatalf("non-strict evidence accepted: %s", out)
	}
	if out, code := rc(0, evFor(0, true, "S", 1, "fail")); code == 0 {
		t.Fatalf("failing evidence accepted: %s", out)
	}
	if out, code := rc(0, evFor(1, true, "S", 0, "pass")); code == 0 {
		t.Fatalf("another shard's evidence accepted: %s", out)
	}
	// shard 0 only: incomplete, names the missing shard
	if out, code := rc(0, evFor(0, true, "S", 0, "pass")); code != 0 {
		t.Fatal(out)
	}
	out, code := f26q(t, "aggregate", "-plan", plan, "-out", filepath.Join(d, "agg.json"), filepath.Join(d, "r0.json"))
	if code == 0 || !strings.Contains(out, "INCOMPLETE") || !strings.Contains(out, "missing [1]") {
		t.Fatalf("partial aggregate: %s", out)
	}
	// shard 1 from another source: the receipt is refused (the plan binds the source)
	if out, code := rc(1, evFor(1, true, "OTHER", 0, "pass")); code == 0 || !strings.Contains(out, "plan qualifies") {
		t.Fatalf("other-source evidence accepted: %s", out)
	}
	// a planless plan is refused outright
	if out, code := f26q(t, "plan", "-tests", filepath.Join(d, "tests.txt"), "-shards", "2", "-out", filepath.Join(d, "nosrc")); code == 0 {
		t.Fatalf("plan without -source accepted: %s", out)
	}
	// a forged receipt (valid receipt edited to another source) still makes the aggregate REFUSED
	if out, code := rc(1, evFor(1, true, "S", 0, "pass")); code != 0 {
		t.Fatal(out)
	}
	rb, _ := os.ReadFile(filepath.Join(d, "r1.json"))
	os.WriteFile(filepath.Join(d, "r1.json"), []byte(strings.Replace(string(rb), `"source_hash": "S"`, `"source_hash": "OTHER"`, 1)), 0o644)
	out, code = f26q(t, "aggregate", "-plan", plan, "-out", filepath.Join(d, "agg.json"), filepath.Join(d, "r0.json"), filepath.Join(d, "r1.json"))
	if code == 0 || !strings.Contains(out, "REFUSED") {
		t.Fatalf("mixed-source aggregate: %s", out)
	}
	// resumed shard 1 on the right source: complete
	if out, code := rc(1, evFor(1, true, "S", 0, "pass")); code != 0 {
		t.Fatal(out)
	}
	out, code = f26q(t, "aggregate", "-plan", plan, "-out", filepath.Join(d, "agg.json"), filepath.Join(d, "r1.json"), filepath.Join(d, "r0.json"))
	if code != 0 || !strings.Contains(out, "COMPLETE: 4 tests") {
		t.Fatalf("complete aggregate: %s", out)
	}
	// carrying: a head plan that ran only C, with A, B, D carried from the base aggregate by an impact result
	hd := filepath.Join(d, "head")
	os.MkdirAll(hd, 0o755)
	os.WriteFile(filepath.Join(hd, "tests.txt"), []byte("C\n"), 0o644)
	f26q(t, "plan", "-tests", filepath.Join(hd, "tests.txt"), "-shards", "1", "-source", "S2", "-out", hd)
	ev := writeEv(t, hd, "ev.json", true, "S2", 0, []evRes{{"C", "pass", true, ""}})
	if out, code := f26q(t, "receipt", "-plan", filepath.Join(hd, "plan.json"), "-shard", "0", "-evidence", ev, "-out", filepath.Join(hd, "r0.json")); code != 0 {
		t.Fatal(out)
	}
	im, _ := json.Marshal(impactResult{SelectedNames: []string{"C"}, Unselected: []string{"A", "B", "D"}})
	os.WriteFile(filepath.Join(hd, "impact.json"), im, 0o644)
	out, code = f26q(t, "aggregate", "-plan", filepath.Join(hd, "plan.json"), "-out", filepath.Join(hd, "agg.json"),
		"-carry-base", filepath.Join(d, "agg.json"), "-carry-impact", filepath.Join(hd, "impact.json"), filepath.Join(hd, "r0.json"))
	if code != 0 || !strings.Contains(out, "COMPLETE: 4 tests (3 carried)") {
		t.Fatalf("carried aggregate: %s", out)
	}
	// an impact result that selected more than the plan ran is refused
	im, _ = json.Marshal(impactResult{SelectedNames: []string{"B", "C"}, Unselected: []string{"A", "D"}})
	os.WriteFile(filepath.Join(hd, "impact2.json"), im, 0o644)
	if out, code := f26q(t, "aggregate", "-plan", filepath.Join(hd, "plan.json"), "-out", filepath.Join(hd, "agg2.json"),
		"-carry-base", filepath.Join(d, "agg.json"), "-carry-impact", filepath.Join(hd, "impact2.json"), filepath.Join(hd, "r0.json")); code == 0 {
		t.Fatalf("carry with an unrun selected test accepted: %s", out)
	}
}

func TestStaticHookcondOnToy(t *testing.T) {
	d := writePkg(t, map[string]string{"zeros3.go": toyProd + "var authCommitHook func()\n", "z_test.go": toyTest + `
func g1On() bool { return authCommitHook != nil }
func branchy(t *testing.T) { if g1On() { t.Log() } }
func TestBranchy(t *testing.T) { branchy(t) }
func fixtureImage(t *testing.T) { if g1On() {} }
func TestFixtureOnly(t *testing.T) { fixtureImage(t) }
`})
	m, err := loadPkg(d)
	if err != nil {
		t.Fatal(err)
	}
	_ = m
	out, code := f26q(t, "hookcond", "-root", d)
	if code != 0 || strings.TrimSpace(out) != "TestBranchy" {
		t.Fatalf("hookcond = %q", out)
	}
}

// The engine embeds its own source (//go:embed zeros3.go) and some tests read zeros3.go as data: a change that
// touches no declaration they execute still changes their input. Both kinds are selected on any byte change of the
// named file, including a comment-only one; an unrelated test is not.
func TestImpactEmbedAndSourceReaders(t *testing.T) {
	prod := strings.Replace(toyProd, "package main\n", "package main\n\nimport _ \"embed\"\n", 1) + `
//go:embed zeros3.go
var ownSource []byte

func verified() bool { return len(ownSource) > 0 }
`
	tst := strings.Replace(toyTest, `import "testing"`, `import ("os"; "testing")`, 1) + `
func TestTrust(t *testing.T)  { _ = verified() }
func TestReader(t *testing.T) { b, _ := os.ReadFile("zeros3.go"); _ = b }
func TestOther(t *testing.T)  { _ = helperA() }
`
	cm := covMap{Tests: map[string][]string{"TestTrust": {"func verified"}, "TestReader": {}, "TestOther": {"func helperA"},
		"TestPut": {"method Store.Put"}, "TestGet": {"method Store.Get"}, "TestHelper": {"func helperA"}, "TestLimit": {}}}
	p := filepath.Join(t.TempDir(), "cov.json")
	b, _ := json.Marshal(cm)
	os.WriteFile(p, b, 0o644)
	base := writePkg(t, map[string]string{"zeros3.go": prod, "z_test.go": tst})
	all := []string{"TestGet", "TestHelper", "TestLimit", "TestOther", "TestPut", "TestReader", "TestTrust"}
	for _, edit := range []struct{ name, from, to string }{
		{"code edit in unused()", "func unused()              {}", "func unused()              { _ = 1 }"},
		{"comment only", "func main()                {}", "func main()                {} // note"},
	} {
		head := writePkg(t, map[string]string{"zeros3.go": strings.Replace(prod, edit.from, edit.to, 1), "z_test.go": tst})
		r := impact(base, head, p, all, nil, nil)
		if got, want := names(r), []string{"TestReader", "TestTrust"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: selected %v, want %v (why %v, changed %v)", edit.name, got, want, r.Why, r.Changed)
		}
	}
	// the source-literal model sees file names only as whole literals naming a file in the package directory
	m, err := loadPkg(base)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.Embed["ownSource"], []string{"zeros3.go"}) || !reflect.DeepEqual(m.byKey["func TestReader"].Files, []string{"zeros3.go"}) ||
		len(m.byKey["func TestOther"].Files) != 0 {
		t.Fatalf("embed %v files %v", m.Embed, m.byKey["func TestReader"].Files)
	}
}

// A changed struct's field names propagate only through field uses (selectors and literal keys): a bare local
// variable that shares a field's name is not a use of the field.
func TestImpactFieldPropagation(t *testing.T) {
	prod := toyProd + "\ntype cfg struct{ lim int }\n\nfunc newCfg() *cfg { return &cfg{lim: 1} }\n"
	tst := toyTest + `
func TestUsesField(t *testing.T) { c := newCfg(); _ = c.lim }
func TestLocalNamedH(t *testing.T) { h := 3; _ = h; _ = helperA() }
`
	cm := covMap{Tests: map[string][]string{"TestUsesField": {}, "TestLocalNamedH": {}, "TestPut": {}, "TestGet": {}, "TestHelper": {}, "TestLimit": {}}}
	p := filepath.Join(t.TempDir(), "cov.json")
	b, _ := json.Marshal(cm)
	os.WriteFile(p, b, 0o644)
	base := writePkg(t, map[string]string{"zeros3.go": prod, "z_test.go": tst})
	head := writePkg(t, map[string]string{"zeros3.go": strings.Replace(prod, "struct{ lim int }", "struct{ lim, h int }", 1), "z_test.go": tst})
	r := impact(base, head, p, []string{"TestGet", "TestHelper", "TestLimit", "TestLocalNamedH", "TestPut", "TestUsesField"}, nil, nil)
	if got, want := names(r), []string{"TestUsesField"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("selected %v, want %v (why %v)", got, want, r.Why)
	}
}

// -invariant (post-holdout option): a regenerated identity pair that changed together is not a production change;
// tests naming it in their own code stay selected; when only one of the pair changed nothing is dropped; and with
// the option unset the frozen behaviour is unchanged.
func TestImpactInvariantPair(t *testing.T) {
	prod := strings.Replace(toyProd, "package main\n", "package main\n\nimport _ \"embed\"\n", 1) + `
//go:embed zeros3.go
var ownSource []byte

const genID = "x"

func digest(b []byte) int { _ = "zeros3.go"; return len(b) }

func verified() bool { return digest(ownSource) > 0 && genID != "" }
`
	tst := strings.Replace(toyTest, `import "testing"`, `import ("os"; "testing")`, 1) + `
func TestTrust(t *testing.T)  { _ = verified() }
func TestReader(t *testing.T) { b, _ := os.ReadFile("zeros3.go"); _ = b }
func TestNames(t *testing.T)  { _ = genID }
func TestOther(t *testing.T)  { _ = helperA() }
`
	cm := covMap{Tests: map[string][]string{"TestTrust": {"func verified", "func digest"}, "TestReader": {}, "TestNames": {}, "TestOther": {"func helperA"},
		"TestPut": {"method Store.Put"}, "TestGet": {"method Store.Get"}, "TestHelper": {"func helperA"}, "TestLimit": {}}}
	p := filepath.Join(t.TempDir(), "cov.json")
	b, _ := json.Marshal(cm)
	os.WriteFile(p, b, 0o644)
	base := writePkg(t, map[string]string{"zeros3.go": prod, "z_test.go": tst})
	all := []string{"TestGet", "TestHelper", "TestLimit", "TestNames", "TestOther", "TestPut", "TestReader", "TestTrust"}
	edit := strings.Replace(prod, "func unused()              {}", "func unused()              { _ = 1 }", 1)
	both := writePkg(t, map[string]string{"zeros3.go": strings.Replace(edit, `genID = "x"`, `genID = "y"`, 1), "z_test.go": tst})
	one := writePkg(t, map[string]string{"zeros3.go": edit, "z_test.go": tst})
	defer func() { invariantKeys, labelOnly = nil, nil }()
	for _, c := range []struct {
		name string
		inv  []string
		head string
		want []string
	}{
		{"frozen", nil, both, []string{"TestNames", "TestReader", "TestTrust"}},
		{"pair kept by a file-name literal", []string{"var ownSource", "const genID"}, both, []string{"TestNames", "TestReader", "TestTrust"}},
		{"pair dropped", []string{"var ownSource", "const genID", "label"}, both, []string{"TestNames", "TestReader"}},
		{"half a pair", []string{"var ownSource", "const genID"}, one, []string{"TestReader", "TestTrust"}},
	} {
		invariantKeys, labelOnly = nil, nil
		for _, k := range c.inv {
			if k == "label" {
				labelOnly = map[string]bool{"func digest": true}
			} else {
				invariantKeys = append(invariantKeys, k)
			}
		}
		r := impact(base, c.head, p, all, nil, nil)
		if got := names(r); !reflect.DeepEqual(got, c.want) {
			t.Fatalf("%s: selected %v, want %v (why %v, changed %v)", c.name, got, c.want, r.Why, r.Changed)
		}
	}
}
