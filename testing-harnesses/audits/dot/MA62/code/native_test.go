package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func ma62Fingerprint(t *testing.T, g *rgGraph, e *rgEval, oracles int, whole, fixPins bool) ([32]byte, [32]byte) {
	h := sha256.New()
	for i, n := range g.nodes {
		o := n.opts[e.sel[i]]
		fmt.Fprintf(h, "%x %d %d %t %t %d %x %v\n", n.sha, e.sel[i], o.kind, o.canon, o.splice, o.depth, o.sum, o.label)
		for _, b := range o.bases {
			fmt.Fprintf(h, "%x ", g.nodes[b].sha)
		}
		for _, c := range o.comps {
			fmt.Fprintf(h, "%x:%d ", g.csha[c], g.cphys[c])
		}
		fmt.Fprintf(h, "<%d>\n", e.req[i])
	}
	fmt.Fprintf(h, "%v %d %d %d %d %d", e.ref, e.bytes, e.meta, e.writes, e.evals, oracles)
	var choices [32]byte
	copy(choices[:], h.Sum(nil))
	st := e.state("native", whole)
	if fixPins {
		// Split receipt: pin-facing diagnostic changes are intentional only in
		// the separate correction; all other fields still compare bit-exact.
		var extra int
		for i, nd := range g.nodes {
			v := int32(i)
			if e.req[v] == 1 && e.opt(v).kind == rgCDC && (!e.live[v] || nd.extDep > 0) {
				extra++
			}
		}
		st.Pins -= extra
		st.CDC += extra
	}
	body, err := json.Marshal(st)
	mustOK(t, err)
	return choices, sha256.Sum256(body)
}
func ma62NativePanel(t *testing.T, l *authLab, fam string) {
	for _, lane := range []struct {
		name, scope string
		read        float64
	}{{"current", "", 0}, {"local", "", 0}, {"single", "fam0/", 0}, {"edmonds", "", 0}, {"oracle", "fam1/", 0}, {"global", "", 0}, {"global", "", 0.1}} {
		if fam != "df32" && lane.scope != "" {
			continue
		}
		p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: lane.name, Discovery: "region"})
		p = df24NoCache(p)
		if lane.scope != "" {
			p.Bucket, p.Prefix = "b", lane.scope
		}
		g := df24Graph(t, l.s, p)
		g.partition()
		e, k := g.solve(lane.name, lane.read)
		for _, part := range g.parts {
			if !e.feasibleAll(part) {
				t.Fatal("unfeasible", lane.name, lane.scope)
			}
		}
		choices, stats := ma62Fingerprint(t, g, e, k, true, os.Getenv("MA62_EXPECT_PIN_FIX") == "1")
		t.Logf("MA62NATIVE family=%s mode=%s scope=%q read=%g parts=%d bytes=%d evals=%d options=%x selection=%x states=%x", fam, lane.name, lane.scope, lane.read, len(g.parts), e.bytes, e.evals, df24Sig(g), choices, stats)
		g.close()
	}
}
func TestMA62Native(t *testing.T) {
	root, fam := os.Getenv("MA62_FIXTURES"), os.Getenv("MA62_FAMILY")
	if root == "" || fam == "" {
		ma62NativePanel(t, df32Lab(t), "df32")
		return
	}
	l := &authLab{t: t, dir: t.TempDir()}
	mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
	l.open()
	defer l.close()
	ma62NativePanel(t, l, fam)
}
func TestMA62PublishedNativePins(t *testing.T) {
	l := df32Lab(t)
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region", Apply: true})
	r, err := l.s.AuthorityOptimize(t.Context(), df24NoCache(p))
	mustOK(t, err)
	if r.Applied == 0 || r.Failed != 0 {
		t.Fatal("initial publication did not exercise transitions", r.Applied, r.Failed)
	}
	l.exact("before pin report")
	l.verifyOK("before pin report")
	l.close()
	l.open()
	l.exact("after reopened optimizer plan")
	l.verifyOK("after reopened optimizer plan")
	files, err := l.s.authFiles()
	mustOK(t, err)
	slices.SortFunc(files, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
	native := sha256.New()
	children := map[[32]byte]int{}
	for _, f := range files {
		rec, er := l.s.authLoad(f)
		mustOK(t, er)
		if rec == nil {
			continue
		}
		fmt.Fprintf(native, "%x %v %v %v %v", f, rec.Form, rec.Pieces, rec.Bases, rec.Root)
		for _, b := range rec.Bases {
			children[b.SHA]++
		}
	}
	t.Logf("MA62APPLIED changed=%d state=%x", r.Applied, native.Sum(nil))
	keys := make([]string, 0, len(l.want))
	for k := range l.want {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		man := l.man(k)
		sha, err := decodeHexSHA256(man.ObjectSHA256)
		mustOK(t, err)
		if children[sha] == 0 {
			continue
		}
		q := df24Policy(OptimizePolicy{Profile: "archive", Discovery: "region"})
		q.Bucket, q.Prefix = "b", k
		g := df24Graph(t, l.s, df24NoCache(q))
		v, ok := g.idx[sha]
		if !ok {
			g.close()
			continue
		}
		nd := g.nodes[v]
		var cdc int32 = -1
		for i, o := range nd.opts {
			if o.kind == rgCDC {
				cdc = int32(i)
				break
			}
		}
		if nd.extDep == 0 || cdc < 0 {
			g.close()
			continue
		}
		e := newRGEval(g, g.currentSel())
		e.set(v, cdc)
		if e.req[v] != 1 || !e.feasible(v) || e.metaOf[v] == 0 {
			g.close()
			continue
		}
		st := e.state("forced actual CDC alternate", false)
		altPartPins := 0
		for i, n := range g.nodes {
			if int32(i) == v || e.req[i] == 0 {
				continue
			}
			o := e.opt(int32(i))
			if o.kind == rgKeep && n.cur.Form == authFormPin || o.kind == rgCDC && (e.req[i] > 1 || !e.live[i] || n.extDep > 0) {
				altPartPins++
			}
		}
		t.Logf("MA62NATIVEPIN key=%q extDepth=%d req=%d charged=%d report_cdc=%d report_pins=%d required_pins=%d", k, nd.extDep, e.req[v], e.metaOf[v], st.CDC, st.Pins, altPartPins+1)
		g.close()
		if os.Getenv("MA62_EXPECT_PIN_FIX") == "1" && st.Pins != altPartPins+1 {
			t.Fatal("required external pin not counted")
		}
		return
	}
	t.Fatal("published fixture did not supply a scoped eligible CDC alternate with a real outside dependent")
}
