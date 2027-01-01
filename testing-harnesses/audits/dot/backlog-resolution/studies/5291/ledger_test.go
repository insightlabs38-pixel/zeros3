package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func fixture(t *testing.T) ([]Spec, string) {
	t.Helper()
	if root := os.Getenv("ZS_LEASE_FIXTURE"); root != "" {
		b, e := os.ReadFile(filepath.Join(root, "lease-index.json"))
		if e != nil {
			t.Fatal(e)
		}
		var specs []Spec
		if e = json.Unmarshal(b, &specs); e != nil {
			t.Fatal(e)
		}
		if len(specs) < 5 {
			t.Fatal("expected native version fixture")
		}
		for _, s := range specs {
			if e = s.validate(); e != nil {
				t.Fatal(e)
			}
			for _, p := range s.Parts {
				if e = verify(filepath.Join(root, p.Kind, p.SHA256), p); e != nil {
					t.Fatal(e)
				}
			}
		}
		return specs, root
	}
	root := t.TempDir()
	for _, d := range []string{"chunks", "manifests", "records"} {
		if e := os.Mkdir(filepath.Join(root, d), 0700); e != nil {
			t.Fatal(e)
		}
	}
	// Use actual Go standard-library source bytes, not claims of native geometry.
	path := filepath.Join(os.Getenv("ZS_GO_ROOT"), "src", "go", "parser", "parser.go")
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	put := func(kind string, b []byte) Part {
		p := Part{kind, digest(b), int64(len(b))}
		if e = os.WriteFile(filepath.Join(root, kind, p.SHA256), b, 0600); e != nil {
			t.Fatal(e)
		}
		return p
	}
	a, c, d := put("chunks", b[:8192]), put("chunks", b[8192:16384]), put("chunks", b[16384:24576])
	s := func(k, v string, ps ...Part) Spec {
		m := put("manifests", canonical(ps))
		body := digest(canonical(ps))
		return Spec{"real-go-reference", k, v, m.SHA256, body, body, 0, append([]Part{m}, ps...)}
	}
	return []Spec{s("old", "v1", a, c), s("alias", "v1", a, c), s("new", "v2", a, d), s("other", "v3", d), s("alias2", "v2", a, d)}, root
}
func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func state(t *testing.T, l Ledger, cap int64) (State, map[string]Part, int64) {
	t.Helper()
	var s State
	var m map[string]Part
	var n int64
	must(t, l.locked(cap, func(a *State) error { s = *a; var e error; m, n, e = union(a); return e }))
	return s, m, n
}
func stageAll(t *testing.T, l Ledger, cap, now int64, s Spec, token uint64, root string) {
	t.Helper()
	for _, p := range s.Parts {
		must(t, l.Stage(cap, now, s, token, p, filepath.Join(root, p.Kind, p.SHA256)))
	}
	must(t, l.Ready(cap, now, s, token))
}
func physical(t *testing.T, l Ledger) int64 {
	t.Helper()
	fs, e := os.ReadDir(filepath.Join(l.Dir, "parts"))
	must(t, e)
	var n int64
	for _, f := range fs {
		i, e := f.Info()
		must(t, e)
		n += i.Size()
	}
	return n
}
func measure(t *testing.T, specs []Spec) (int64, int64) {
	t.Helper()
	s := State{Next: uint64(len(specs)), Entries: map[string]Entry{}}
	var logical int64
	for i, a := range specs {
		s.Entries[key(a)] = Entry{a, uint64(i + 1), false, 99}
		for _, p := range a.Parts {
			logical += p.Length
		}
	}
	_, n, e := union(&s)
	must(t, e)
	return n, logical
}
func TestLeaseUnionAndExpiry(t *testing.T) {
	specs, root := fixture(t)
	cap, logical := measure(t, specs)
	if cap >= logical {
		t.Fatal("expected overlap")
	}
	l := Ledger{Dir: t.TempDir()}
	tokens := map[string]uint64{}
	for i, s := range specs {
		tok, e := l.Reserve(cap, 1, int64(10+i), s)
		must(t, e)
		tokens[key(s)] = tok
		same, e := l.Reserve(cap, 1, int64(10+i), s)
		must(t, e)
		if same != tok {
			t.Fatal("idempotence")
		}
		stageAll(t, l, cap, 1, s, tok, root)
		_, _, n := state(t, l, cap)
		if n > cap || physical(t, l) != n {
			t.Fatal("physical union mismatch")
		}
	}
	s, _, n := state(t, l, cap)
	if n != cap || len(s.Entries) != len(specs) {
		t.Fatal("union")
	}
	for _, e := range s.Entries {
		if !e.Ready {
			t.Fatal("not ready")
		}
	}
	// Separate incompatible request has a unique part; even without staging it cannot reserve.
	extra := specs[0]
	extra.Key = "extra"
	p := Part{"chunks", digest([]byte("new payload")), 11}
	extra.Parts = append(append([]Part(nil), extra.Parts...), p)
	if tok, e := l.Reserve(cap, 2, 99, extra); e == nil || tok != 0 {
		t.Fatal("over capacity accepted")
	}
	must(t, l.Expire(cap, 10))
	s, _, n = state(t, l, cap)
	if len(s.Entries) != len(specs)-1 || physical(t, l) != n {
		t.Fatal("expiry")
	}
	for _, v := range specs[1:] {
		for _, p := range v.Parts {
			must(t, verify(filepath.Join(l.Dir, "parts", p.id()), p))
		}
	}
	if e := l.Ready(cap, 10, specs[0], tokens[key(specs[0])]); e == nil {
		t.Fatal("expired token")
	}
	newer, e := l.Reserve(cap, 10, 99, specs[0])
	must(t, e)
	if newer == tokens[key(specs[0])] {
		t.Fatal("token reused")
	}
	stageAll(t, l, cap, 10, specs[0], newer, root)
	must(t, l.Expire(cap, 100))
	_, _, n = state(t, l, cap)
	if n != 0 || physical(t, l) != 0 {
		t.Fatal("leak")
	}
	t.Logf("versions=%d reserved_union=%d logical=%d saved=%d all_lifetimes_exact=true", len(specs), cap, logical, logical-cap)
}

type request struct {
	Dir, Root, Op, Cut string
	Cap, Now, Until    int64
	Spec               Spec
	Token              uint64
	Part               Part
}

func TestLeaseCutHelper(t *testing.T) {
	raw := os.Getenv("ZS_LEASE_CUT")
	if raw == "" {
		return
	}
	var r request
	must(t, json.Unmarshal([]byte(raw), &r))
	l := Ledger{Dir: r.Dir, Cut: func(s string) {
		if s == r.Cut {
			os.Exit(73)
		}
	}}
	var e error
	switch r.Op {
	case "reserve":
		_, e = l.Reserve(r.Cap, r.Now, r.Until, r.Spec)
	case "stage":
		e = l.Stage(r.Cap, r.Now, r.Spec, r.Token, r.Part, filepath.Join(r.Root, r.Part.Kind, r.Part.SHA256))
	case "ready":
		e = l.Ready(r.Cap, r.Now, r.Spec, r.Token)
	case "expire":
		e = l.Expire(r.Cap, r.Now)
	default:
		t.Fatal("unknown operation")
	}
	must(t, e)
	t.Fatal("cut not reached")
}
func cut(t *testing.T, r request) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run", "^TestLeaseCutHelper$")
	cmd.Env = append(os.Environ(), "ZS_LEASE_CUT="+string(canonical(r)))
	b, e := cmd.CombinedOutput()
	ex, ok := e.(*exec.ExitError)
	if !ok || ex.ExitCode() != 73 {
		t.Fatalf("cut %s: %v %s", r.Cut, e, b)
	}
}
func TestLeaseCrashBoundaries(t *testing.T) {
	specs, root := fixture(t)
	cap, _ := measure(t, specs)
	spec := specs[0]
	for _, at := range []string{"ledger-before-rename", "ledger-durable"} {
		l := Ledger{Dir: t.TempDir()}
		r := request{Dir: l.Dir, Root: root, Cap: cap, Now: 1, Until: 5, Spec: spec, Op: "reserve", Cut: at}
		cut(t, r)
		s, _, _ := state(t, l, cap)
		_, ok := s.Entries[key(spec)]
		if ok != (at == "ledger-durable") {
			t.Fatal("reserve cut")
		}
		tok, e := l.Reserve(cap, 1, 5, spec)
		must(t, e)
		r.Token = tok
		r.Part = spec.Parts[0]
		for _, pAt := range []string{"part-before-rename", "part-durable"} {
			r.Op = "stage"
			r.Cut = pAt
			cut(t, r)
			_, _, _ = state(t, l, cap)
			e := verify(filepath.Join(l.Dir, "parts", r.Part.id()), r.Part)
			if (e == nil) != (pAt == "part-durable") {
				t.Fatal("part cut")
			}
		}
		for _, p := range spec.Parts {
			must(t, l.Stage(cap, 1, spec, tok, p, filepath.Join(root, p.Kind, p.SHA256)))
		}
		r.Op = "ready"
		r.Cut = at
		cut(t, r)
		s, _, _ = state(t, l, cap)
		if s.Entries[key(spec)].Ready != (at == "ledger-durable") {
			t.Fatal("ready cut")
		}
		must(t, l.Ready(cap, 1, spec, tok))
		r.Op = "expire"
		r.Now = 5
		r.Cut = at
		cut(t, r)
		s, _, _ = state(t, l, cap)
		_, ok = s.Entries[key(spec)]
		if ok != (at == "ledger-before-rename") {
			t.Fatal("expiry cut")
		}
		must(t, l.Expire(cap, 5))
		if physical(t, l) != 0 {
			t.Fatal("post-expiry cleanup")
		}
	}
	t.Log("10 subprocess exits across reserve, staging, ready, expiry; restart receipts exact")
}
func TestSourceMismatchNoPublication(t *testing.T) {
	specs, root := fixture(t)
	cap, _ := measure(t, specs)
	l := Ledger{Dir: t.TempDir()}
	s := specs[0]
	tok, e := l.Reserve(cap, 1, 5, s)
	must(t, e)
	p := s.Parts[0]
	b, e := os.ReadFile(filepath.Join(root, p.Kind, p.SHA256))
	must(t, e)
	b = bytes.Clone(b)
	b[0] ^= 1
	bad := filepath.Join(t.TempDir(), "wrong")
	must(t, os.WriteFile(bad, b, 0600))
	if e = l.Stage(cap, 1, s, tok, p, bad); e == nil {
		t.Fatal("mismatch")
	}
	if e = l.Ready(cap, 1, s, tok); e == nil {
		t.Fatal("ready incomplete")
	}
	if physical(t, l) != 0 {
		t.Fatal("partial published")
	}
	stageAll(t, l, cap, 1, s, tok, root)
}

func TestConcurrentReservations(t *testing.T) {
	specs, root := fixture(t)
	base := specs[0]
	n, _ := measure(t, []Spec{base})
	l := Ledger{Dir: t.TempDir()}
	// Requests share the same immutable closure but not the same logical identity.
	const count = 16
	type result struct {
		s   Spec
		tok uint64
		e   error
	}
	ch := make(chan result, count)
	for i := 0; i < count; i++ {
		s := base
		s.Key = base.Key + string(rune('A'+i))
		go func() { tok, e := l.Reserve(n, 1, 5, s); ch <- result{s, tok, e} }()
	}
	res := make([]result, 0, count)
	tokens := map[uint64]bool{}
	for i := 0; i < count; i++ {
		r := <-ch
		must(t, r.e)
		if tokens[r.tok] || r.tok == 0 {
			t.Fatal("token repeated")
		}
		tokens[r.tok] = true
		res = append(res, r)
	}
	for _, r := range res {
		go func() {
			var e error
			for _, p := range r.s.Parts {
				e = l.Stage(n, 1, r.s, r.tok, p, filepath.Join(root, p.Kind, p.SHA256))
				if e != nil {
					break
				}
			}
			if e == nil {
				e = l.Ready(n, 1, r.s, r.tok)
			}
			ch <- result{e: e}
		}()
	}
	for i := 0; i < count; i++ {
		must(t, (<-ch).e)
	}
	s, _, reserved := state(t, l, n)
	if len(s.Entries) != count || reserved != n || physical(t, l) != n {
		t.Fatal("concurrent shared reservation")
	}
	must(t, l.Expire(n, 5))
	if physical(t, l) != 0 {
		t.Fatal("expiry")
	}
	// Competing distinct closures with a one-entry payload cap cannot both reserve.
	l = Ledger{Dir: t.TempDir()}
	a, b := base, base
	a.Key = "a"
	b.Key = "b"
	a.Parts = append(append([]Part(nil), a.Parts...), Part{"chunks", digest([]byte("a")), 1})
	b.Parts = append(append([]Part(nil), b.Parts...), Part{"chunks", digest([]byte("b")), 1})
	for _, s := range []Spec{a, b} {
		go func() { tok, e := l.Reserve(n+1, 1, 5, s); ch <- result{s, tok, e} }()
	}
	ok := 0
	for i := 0; i < 2; i++ {
		r := <-ch
		if r.e == nil {
			ok++
		}
	}
	if ok != 1 {
		t.Fatal("capacity was not exclusive")
	}
	t.Log("16 independent simultaneous alias reservations; one winner for competing distinct payloads")
}
