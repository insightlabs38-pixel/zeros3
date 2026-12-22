package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// jhTestBlock builds a history of n versions with random small edits and its block over the first version.
func jhTestBlock(t testing.TB, seed uint64, n int) (vs [][]byte, blob []byte) {
	r := rand.New(rand.NewPCG(seed, 138))
	word := func() []byte { return []byte(fmt.Sprintf("%x ", r.Uint64()>>uint(r.IntN(50)))) }
	var v []byte
	for len(v) < 200<<10 {
		v = append(v, word()...)
	}
	vs = append(vs, v)
	var ms []jhEdit
	for i := 1; i < n; i++ {
		p := r.IntN(len(vs))
		w := bytes.Clone(vs[p])
		for range 1 + r.IntN(12) {
			at, cut := r.IntN(len(w)), r.IntN(200)
			var ins []byte
			for range r.IntN(20) {
				ins = append(ins, word()...)
			}
			w = append(append(bytes.Clone(w[:at]), ins...), w[min(at+cut, len(w)):]...)
		}
		x, err := dwDcoreBuildIndex([][]byte{vs[p]}, dwDcoreLocalParams([]int{rgDefaultLocality}))
		if err != nil {
			t.Fatal(err)
		}
		vs = append(vs, w)
		ms = append(ms, jhEdit{sha256.Sum256(w), int64(len(w)), p, x.MatchLocal(w, rgDefaultLocality)})
	}
	return vs, jhEncode([]xdBaseRef{{sha256.Sum256(v), int64(len(v))}}, ms, seed%2 == 1)
}

func jhBytes(h *jhBlock, i int, base []byte, span int64) ([]byte, error) {
	if _, err := h.path(i); err != nil {
		return nil, err
	}
	var out []byte
	for a := int64(0); a < h.m[i].size; a += span {
		p, err := h.frame(i, a, min(a+span, h.m[i].size), 0)
		if err != nil {
			return nil, err
		}
		for k := range p.rel {
			tp, n, b, off, data := p.op(k)
			if tp != int64(len(out)) {
				return nil, fmt.Errorf("op at %d, output at %d", tp, len(out))
			}
			if b < 0 {
				out = append(out, data...)
			} else {
				out = append(out, base[off:off+n]...)
			}
		}
	}
	return out, nil
}

func TestDF138BlockRoundTrip(t *testing.T) {
	for seed := range uint64(6) {
		vs, blob := jhTestBlock(t, seed, 30)
		h, err := jhOpen(blob)
		mustOK(t, err)
		for i, v := range vs[1:] {
			k := h.find(sha256.Sum256(v), int64(len(v)))
			if k != i {
				t.Fatal("member", i, "found at", k)
			}
			for _, span := range []int64{jhFrameSpan, 4097} {
				got, err := jhBytes(h, k, vs[0], span)
				mustOK(t, err)
				if !bytes.Equal(got, v) {
					t.Fatalf("seed %d member %d differs", seed, i)
				}
			}
		}
	}
}

// jhHistory is a branching text history: every version edits one of the three before it.
func jhHistory(seed uint64, n, size int) (vs [][]byte) {
	r := rand.New(rand.NewPCG(seed, 1380))
	word := func() []byte { return []byte(fmt.Sprintf("%x ", r.Uint64()>>uint(r.IntN(50)))) }
	var v []byte
	for len(v) < size {
		v = append(v, word()...)
	}
	for vs = [][]byte{v}; len(vs) < n; {
		w := bytes.Clone(vs[max(0, len(vs)-1-r.IntN(3))])
		for range 4 + r.IntN(12) {
			at := r.IntN(len(w))
			var ins []byte
			for range 1 + r.IntN(30) {
				ins = append(ins, word()...)
			}
			w = append(append(bytes.Clone(w[:at]), ins...), w[min(at+r.IntN(200), len(w)):]...)
		}
		vs = append(vs, w)
	}
	return vs
}

// jhMembers is the joint members of a store by key, with their records.
func jhMembers(t *testing.T, l *authLab) map[string]*authRecord {
	out := map[string]*authRecord{}
	for k, data := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(data))
		mustOK(t, err)
		if rec != nil && rec.Form == authFormDelta {
			if b, err := l.s.authRecordBlob(rec); err == nil && string(b[:4]) == jhMagic {
				out[k] = rec
			}
		}
	}
	return out
}

func jhStore(t *testing.T, seed uint64, n int) (*authLab, OptimizePolicy) {
	l := newAuthLab(t)
	for i, v := range jhHistory(seed, n, 300<<10) {
		l.put(fmt.Sprintf("rel/%02d", i), v)
	}
	pol := defaultServeOptimizePolicy()
	if rep := l.optimize(pol); rep.Failed != 0 || rep.Applied == 0 {
		t.Fatalf("optimize: %+v", rep)
	}
	return l, pol
}

// TestDF138JointLifecycle: a history planned into joint blocks reads exactly whole and by range, long reads included, over
// reopen, reclamation, transfer, repair, the loss of members others were stated against, and the loss of the base.
func TestDF138JointLifecycle(t *testing.T) {
	const n = 24
	l, pol := jhStore(t, 1, n)
	ms := jhMembers(t, l)
	if len(ms) < n*2/3 {
		t.Fatalf("only %d of %d versions live in a block", len(ms), n)
	}
	blocks := map[[32]byte]bool{}
	for k, r := range ms {
		blocks[r.Pieces[0].SHA] = true
		if r.Depth != 1 || len(r.Bases) != 1 {
			t.Fatalf("%s: depth %d, %d bases", k, r.Depth, len(r.Bases))
		}
	}
	if len(blocks) > 4 {
		t.Fatalf("%d blocks", len(blocks))
	}
	raw, err := os.ReadFile(filepath.Join(l.dir, "FORMAT.json"))
	mustOK(t, err)
	if !strings.Contains(string(raw), `"jhist1"`) {
		t.Fatalf("FORMAT.json does not carry jhist1: %s", raw)
	}
	ranges := func(stage string) {
		t.Helper()
		r := rand.New(rand.NewPCG(7, 138))
		for k, want := range l.want {
			for _, span := range []int64{1, 4 << 10, jhFrameSpan + 5, 200 << 10} {
				a := r.Int64N(int64(len(want)))
				b := min(int64(len(want))-1, a+span)
				if got := repReadAll(t, l.s, l.man(k), byteRange{a, b}); !bytes.Equal(got, want[a:b+1]) {
					t.Fatalf("%s: %s [%d,%d] differs", stage, k, a, b)
				}
			}
		}
	}
	l.exact("joint")
	ranges("joint")
	l.verifyOK("joint")

	var key string
	for k := range ms {
		key = max(key, k)
	}
	sha := ms[key].SHA
	caps := l.s.AuthorityCaps()
	caps.Features = slices.DeleteFunc(caps.Features, func(f string) bool { return f == authJointFeature })
	if err := l.s.ExportAuthorityClosureFor(sha, caps, nil, io.Discard); err == nil {
		t.Fatal("exported a joint record to a peer without jhist1")
	}
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosure(sha, &wire))
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dst.put(key, l.want[key])
	dst.exact("imported")
	dst.verifyOK("imported")
	if raw, _ := os.ReadFile(filepath.Join(dst.dir, "FORMAT.json")); !strings.Contains(string(raw), `"jhist1"`) {
		t.Fatal("import did not raise jhist1")
	}

	l.reclaim()
	l.close()
	l.open()
	l.exact("reopened")
	ranges("reopened")
	l.verifyOK("reopened")
	mustOK(t, l.s.AuthorityRepairObject(sha, l.want[key]))
	l.exact("repaired")

	// every other version goes: members stay readable through the edits of retired ones, with no record of theirs left
	base := ms[key].Bases[0].SHA
	gone := map[[32]byte]bool{}
	for i := 1; i < n; i += 2 {
		k := fmt.Sprintf("rel/%02d", i)
		h := sha256.Sum256(l.want[k])
		if h == base {
			continue
		}
		gone[h] = true
		mustOK(t, l.s.DeleteObject("b", k))
		delete(l.want, k)
	}
	l.s.maintPruneHistory(0)
	l.reclaim()
	for h := range gone {
		if r, err := l.s.authLoad(h); err != nil || r != nil {
			t.Fatalf("a retired member's record stays: %v %v", r != nil, err)
		}
	}
	l.exact("half retired")
	ranges("half retired")
	l.verifyOK("half retired")

	// the base itself goes: its record is held until a plan moves the members
	for k, v := range l.want {
		if sha256.Sum256(v) == base {
			mustOK(t, l.s.DeleteObject("b", k))
			delete(l.want, k)
		}
	}
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("base retired")
	for range 2 {
		if rep := l.optimize(pol); rep.Failed != 0 {
			t.Fatalf("replan: %+v", rep)
		}
		l.exact("replanned")
		l.reclaim()
	}
	if r, err := l.s.authLoad(base); err != nil || r != nil {
		t.Fatalf("the retired base is still held: %v %v", r != nil, err)
	}
	ranges("replanned")
	l.verifyOK("at the end")
}

// TestDF138JointStable: a second pass changes nothing, and a version that arrives leaves published members alone.
func TestDF138JointStable(t *testing.T) {
	l, pol := jhStore(t, 2, 20)
	if rep := l.optimize(pol); rep.Applied != 0 || rep.Failed != 0 {
		t.Fatalf("the second pass published %d records, failed %d", rep.Applied, rep.Failed)
	}
	before := jhMembers(t, l)
	if len(before) < 10 {
		t.Fatalf("%d members", len(before))
	}
	l.put("rel/20", jhHistory(2, 21, 300<<10)[20])
	if rep := l.optimize(pol); rep.Failed != 0 || rep.Applied > 3 {
		t.Fatalf("one arrival published %d records, failed %d", rep.Applied, rep.Failed)
	}
	for k, r := range before {
		now, err := l.s.authLoad(r.SHA)
		mustOK(t, err)
		if now == nil || !slices.Equal(now.Pieces, r.Pieces) {
			t.Fatalf("%s moved", k)
		}
	}
	l.exact("after an arrival")
	l.verifyOK("after an arrival")

	pol.noJoint = true
	c := newAuthLab(t)
	for i, v := range jhHistory(2, 20, 300<<10) {
		c.put(fmt.Sprintf("rel/%02d", i), v)
	}
	if rep := c.optimize(pol); rep.Failed != 0 || len(jhMembers(t, c)) != 0 {
		t.Fatalf("the ablation wrote joint blocks: %+v", rep)
	}
}

// TestDF138JointDamage: a damaged block fails every read of its members and verification; a record that names a block without it, or
// another base, is refused.
func TestDF138JointDamage(t *testing.T) {
	l, _ := jhStore(t, 3, 12)
	ms := jhMembers(t, l)
	var key string
	for k := range ms {
		key = max(key, k)
	}
	if key == "" {
		t.Fatal("no member")
	}
	good := *ms[key]
	try := func(r authRecord) error {
		c := l.s.newAuthBgCtx()
		defer c.close()
		c.overlay = map[[32]byte]*authRecord{r.SHA: &r}
		b, _, err := c.body(r.SHA, 0, 1)
		if err == nil {
			_, err = io.Copy(io.Discard, io.NewSectionReader(b, 0, r.Size))
		}
		return err
	}
	mustOK(t, try(good))
	for name, f := range map[string]func(r *authRecord){
		"foreign member": func(r *authRecord) { r.SHA[0] ^= 1 },
		"size":           func(r *authRecord) { r.Size++ },
		"base":           func(r *authRecord) { r.Bases = []xdBaseRef{{r.SHA, r.Size}} },
		"base size":      func(r *authRecord) { r.Bases = []xdBaseRef{{r.Bases[0].SHA, r.Bases[0].Size - 1}} },
		"more bases":     func(r *authRecord) { r.Bases = append(slices.Clone(r.Bases), xdBaseRef{r.SHA, r.Size}) },
	} {
		r := good
		f(&r)
		if try(r) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	removeChunkAnyLayout(t, l.s, good.Pieces[0].SHA)
	l.s.purgeReadCaches()
	if try(good) == nil { // the body itself: an object read may fall back to chunks not collected yet
		t.Fatal("read a member whose block is gone")
	}
	if res, err := l.s.Verify(true); err == nil && len(res.Issues) == 0 {
		t.Fatal("verification missed the block")
	}
}

func FuzzDF138Block(f *testing.F) {
	_, blob := jhTestBlock(f, 1, 5)
	f.Add(blob)
	_, blob = jhTestBlock(f, 2, 12)
	f.Add(blob)
	f.Fuzz(func(t *testing.T, b []byte) {
		t0 := time.Now()
		defer func() {
			if d := time.Since(t0); d > 5*time.Second {
				t.Fatal("too slow", d)
			}
		}()
		h, err := jhOpen(b)
		if err != nil {
			return
		}
		for i := range h.m {
			if _, err := h.path(i); err != nil {
				continue
			}
			for a := int64(0); a < min(h.m[i].size, 4*jhFrameSpan); a += jhFrameSpan {
				p, err := h.frame(i, a, min(a+jhFrameSpan, h.m[i].size), 0)
				if err != nil {
					continue
				}
				var n int64
				for k := range p.rel {
					_, m, base, off, data := p.op(k)
					n += m
					if m <= 0 || base < 0 && int64(len(data)) != m || base >= 0 && (off < 0 || off+m > h.bases[h.pathBase(i)].Size) {
						t.Fatal("operation out of bounds")
					}
				}
				if n != p.span {
					t.Fatal("frame not covered")
				}
			}
		}
	})
}
