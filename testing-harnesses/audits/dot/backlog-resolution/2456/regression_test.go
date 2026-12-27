package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type poolMemberDeclaration2425 struct {
	Name, StoreID, Domain, State string
	Capacity                     int64
}
type poolRootDeclaration2425 struct {
	Name  string
	Parts []PoolPart
	Drop  bool
}
type poolLineageDeclaration2425 struct {
	Name    string
	Members []string
	Roots   []poolRootDeclaration2425
}
type poolDeclaration2425 struct {
	ID, Name, Home string
	Copies, Slack  int
	Members        []poolMemberDeclaration2425
	Lineages       []poolLineageDeclaration2425
}

func declarePool2425(c *PoolCatalog) (string, []byte, error) {
	if e := c.check(); e != nil {
		return "", nil, e
	}
	p := poolDeclaration2425{ID: c.ID, Name: c.Name, Home: c.Home, Copies: c.Copies, Slack: c.Slack}
	for _, m := range c.Members {
		p.Members = append(p.Members, poolMemberDeclaration2425{m.Name, m.StoreID, m.Domain, m.State, m.Capacity})
	}
	slices.SortFunc(p.Members, func(a, b poolMemberDeclaration2425) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})
	for _, l := range c.Lineages {
		q := poolLineageDeclaration2425{Name: l.Name, Members: slices.Clone(l.Members)}
		slices.Sort(q.Members)
		for _, r := range l.Roots {
			q.Roots = append(q.Roots, poolRootDeclaration2425{r.Name, slices.Clone(r.Parts), r.Drop})
		}
		p.Lineages = append(p.Lineages, q)
	}
	slices.SortFunc(p.Lineages, func(a, b poolLineageDeclaration2425) int {
		if a.Name < b.Name {
			return -1
		}
		if a.Name > b.Name {
			return 1
		}
		return 0
	})
	b, e := json.Marshal(p)
	if e != nil {
		return "", nil, e
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), b, nil
}
func TestBacklogNativePoolDeclaration2456(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69" {
		t.Fatal("owner")
	}
	cred := Credentials{AccessKeyID: "LOCAL2425", SecretAccessKey: "OwnedLocalPoolDeclaration2425"}
	src, e := OpenStore(t.TempDir())
	must(e)
	defer src.Close()
	srcSrv := httptest.NewServer(NewServer(src, cred, "us-east-1"))
	defer srcSrv.Close()
	var members []PoolMember
	var stores []*Store
	var servers []*httptest.Server
	for i := range 3 {
		s, e := OpenStore(t.TempDir())
		must(e)
		defer s.Close()
		sv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
		defer sv.Close()
		stores = append(stores, s)
		servers = append(servers, sv)
		members = append(members, PoolMember{Name: fmt.Sprintf("store%d", i), Domain: fmt.Sprintf("local-domain%d", i), Endpoint: sv.URL, Capacity: 1 << 30})
	}
	cfg := syncClientConfig{Endpoint: srcSrv.URL, Creds: cred, Region: "us-east-1"}
	p := &poolClient{base: cfg, workers: 2}
	must(p.create("local-pool-declaration", 2, 10, members, true))
	checkCopies := func() (string, []byte) {
		hash, b, e := declarePool2425(p.cat)
		must(e)
		for _, m := range p.cat.Members {
			st, cat, e := poolFetch(p.cfg(m.Name), p.cat.ID, false)
			must(e)
			if cat == nil || st.epoch != p.cat.Epoch || st.seq != p.cat.Seq {
				t.Fatal("native catalog copy", m.Name, st)
			}
			h, _, e := declarePool2425(cat)
			must(e)
			if h != hash {
				t.Fatal("copy declaration differs")
			}
		}
		for _, x := range append([]string{cred.AccessKeyID, cred.SecretAccessKey, srcSrv.URL}, members[0].Endpoint, members[1].Endpoint, members[2].Endpoint) {
			if bytes.Contains(b, []byte(x)) {
				t.Fatal("private runtime leakage")
			}
		}
		if bytes.Contains(b, []byte("Verified")) || bytes.Contains(b, []byte("endpoint")) {
			t.Fatal("custody/endpoint disclosed")
		}
		return hash, b
	}
	empty, _ := checkCopies()
	r, e := src.FileTreeCreate()
	must(e)
	var commits [][32]byte
	for i := range 2 {
		w, e := src.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		fd, e := w.OpenFile(fmt.Sprintf("/file-%d", i), os.O_CREATE|os.O_WRONLY, 0644)
		must(e)
		body := raw[i*(256<<10) : (i+1)*(256<<10)]
		n, e := fd.WriteAt(body, 0)
		must(e)
		if n != len(body) {
			t.Fatal("short write")
		}
		must(fd.Close())
		r, e = w.Commit()
		must(e)
		must(w.Close())
		commits = append(commits, r.commit)
		result, e := p.put(cfg, fmt.Sprintf("tree:%s@%d", r.Tree, r.Gen), false)
		must(e)
		if len(result.Members) != 2 {
			t.Fatal("native copies", result)
		}
		for _, name := range result.Members {
			for j, m := range members {
				if m.Name == name {
					got, e := stores[j].FileTreeRootAt(r.Tree, r.Gen)
					must(e)
					if got.commit != r.commit {
						t.Fatal("actual destination commit")
					}
				}
			}
		}
	}
	populated, b := checkCopies()
	if populated == empty {
		t.Fatal("root intent changed without declaration")
	}
	member := stores[0]
	originalCatalog, e := json.Marshal(p.cat)
	must(e)
	cf := filepath.Join(t.TempDir(), "catalog.json")
	must(os.WriteFile(cf, originalCatalog, 0600))
	plan, e := member.recoveryState()
	must(e)
	plan.PoolDeclarations, e = recoveryPoolFiles(plan.Store, []string{cf})
	must(e)
	wire, e := plan.seal()
	must(e)
	pf := filepath.Join(t.TempDir(), "plan.json")
	must(os.WriteFile(pf, wire, 0600))
	decoded, e := readRecoveryPlan(pf)
	must(e)
	if len(decoded.PoolDeclarations) != 1 || decoded.PoolDeclarations[0].ID != p.cat.ID {
		t.Fatal("exact plan declaration")
	}
	for _, x := range append([]string{cred.AccessKeyID, cred.SecretAccessKey, srcSrv.URL}, members[0].Endpoint, members[1].Endpoint, members[2].Endpoint) {
		if bytes.Contains(wire, []byte(x)) {
			t.Fatal("plan runtime disclosure")
		}
	}
	plain, e := checkRecovery(pf, member.root)
	must(e)
	if !plain.Same || plain.PoolDeclarations != "recorded placement intent, not checked or applied" {
		t.Fatal("ordinary check", plain)
	}
	matched, e := checkRecoveryWithPools(pf, member.root, []string{cf})
	must(e)
	if !matched.Same || !bytes.Contains([]byte(matched.PoolDeclarations), []byte("declarations match")) {
		t.Fatal("exact supplied catalog", matched)
	}
	if _, e = recoveryPoolFiles(plan.Store, []string{cf, cf}); e == nil {
		t.Fatal("duplicate pool")
	}
	if _, e = recoveryPoolFiles(newUUIDv7(), []string{cf}); e == nil {
		t.Fatal("unrelated store")
	}
	bad := filepath.Join(t.TempDir(), "bad.json")
	must(os.WriteFile(bad, append(bytes.Clone(originalCatalog), []byte("{}")...), 0600))
	if _, e = recoveryPoolFiles(plan.Store, []string{bad}); e == nil {
		t.Fatal("trailing catalog accepted")
	}
	// Changing only independently reported observation timestamps/stamp does not create a new intended topology.
	copied, e := json.Marshal(p.cat)
	must(e)
	c, e := parsePoolCatalog(copied)
	must(e)
	c.Seq++
	for i := range c.Lineages {
		for j := range c.Lineages[i].Roots {
			c.Lineages[i].Roots[j].Copies = nil
		}
	}
	h, _, e := declarePool2425(c)
	must(e)
	if h != populated {
		t.Fatal("historical copy observation included")
	}
	// Endpoints are not the semantic declarations; a private projection from a catalog with relocated bindings is stable.
	for i := range c.Members {
		c.Members[i].Endpoint = fmt.Sprintf("https://relocated-%d.invalid", i)
	}
	h, _, e = declarePool2425(c)
	must(e)
	if h != populated {
		t.Fatal("endpoint changes intent")
	}
	relocated, e := json.Marshal(c)
	must(e)
	must(os.WriteFile(cf, relocated, 0600))
	matched, e = checkRecoveryWithPools(pf, member.root, []string{cf})
	must(e)
	if !matched.Same {
		t.Fatal("endpoint/observation-only changes altered intent", matched)
	}
	// Isolate declaration mismatch from the real native catalog storage changes:
	// changing only the explicitly supplied file leaves the member's actual roots unchanged.
	c.member("store2").Capacity += 1 << 28
	off, e := json.Marshal(c)
	must(e)
	must(os.WriteFile(cf, off, 0600))
	mismatchOnly, e := checkRecoveryWithPools(pf, member.root, []string{cf})
	must(e)
	if mismatchOnly.Same || !slices.Contains(mismatchOnly.Different, "pool placement declaration differs from the plan") {
		t.Fatal("explicit supplied intent mismatch did not fail on unchanged native roots", mismatchOnly)
	}
	plain, e = checkRecovery(pf, member.root)
	must(e)
	if !plain.Same || len(plain.Different) != 0 {
		t.Fatal("unchecked declaration changed ordinary current root state", plain)
	}
	// Actual native capacity and home changes are meaningful; all catalog copies must agree after each.
	must(p.change(func(c *PoolCatalog) error { c.member("store2").Capacity += 1 << 28; return nil }))
	capacity, _ := checkCopies()
	if capacity == populated {
		t.Fatal("capacity not declared")
	}
	must(p.rehome("store1", false))
	home, final := checkCopies()
	if home == capacity || home == populated || p.cat.Home != "store1" {
		t.Fatal("home not declared")
	}
	changed, e := json.Marshal(p.cat)
	must(e)
	must(os.WriteFile(cf, changed, 0600))
	mismatch, e := checkRecoveryWithPools(pf, member.root, []string{cf})
	must(e)
	if mismatch.Same || !bytes.Contains([]byte(mismatch.PoolDeclarations), []byte("declarations differ")) {
		t.Fatal("actual changed semantic intent", mismatch)
	}
	plain, e = checkRecovery(pf, member.root)
	must(e)
	// Real pool mutations can also alter the actual backing catalog bucket's
	// native root. An ordinary check must retain every stock root difference,
	// rather than ignoring it merely because the optional intent is unchecked.
	got, e := member.recoveryState()
	must(e)
	stock := *plan
	stock.PoolDeclarations = nil
	wanted := stock.compare(got)
	if plain.Same != wanted.Same || !slices.Equal(plain.Different, wanted.Different) || !slices.Equal(plain.Missing, wanted.Missing) || !slices.Equal(plain.Extra, wanted.Extra) || plain.PoolDeclarations != "recorded placement intent, not checked or applied" {
		t.Fatal("ordinary root-state comparison differs from stock", plain, wanted)
	}
	if wanted.Same || len(wanted.Different) == 0 {
		t.Fatal("actual catalog writes did not change recorded native root", wanted)
	}
	t.Logf("ordinary native catalog root differences preserved: %v", plain.Different)
	if !slices.Contains(mismatch.Different, "pool placement declaration differs from the plan") {
		t.Fatal("actual intent mismatch not explicitly identified", mismatch)
	}
	t.Logf("native pool members=%d lineages=%d captures=%d populated_bytes=%d final_bytes=%d catalog_epoch=%d final_seq=%d", len(p.cat.Members), len(p.cat.Lineages), len(commits), len(b), len(final), p.cat.Epoch, p.cat.Seq)
}
