package main

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

var df136Retired = os.Getenv("ZEROS3_G1_RETIRE_ALL") != "" // every put already has a delta body

// df136Edit makes one realistic edited version of a source's bytes.
var df136Edits = map[string]func(b []byte, r *rand.Rand) []byte{
	"gaps": func(b []byte, r *rand.Rand) []byte { // missing values in 1% of the elements
		b = bytes.Clone(b)
		for range len(b) / 800 {
			binary.LittleEndian.PutUint64(b[r.IntN(len(b)/8)*8:], math.Float64bits(math.NaN()))
		}
		return b
	},
	"rows": func(b []byte, r *rand.Rand) []byte { // rows cut out and text inserted
		b = bytes.Clone(b)
		for range 12 {
			at := r.IntN(len(b)-5000) / 8 * 8
			b = slices.Delete(b, at, at+8*(1+r.IntN(500)))
			b = slices.Insert(b, r.IntN(len(b)), []byte(strings.Repeat("recalibrated by hand; ", 1+r.IntN(20)))...)
		}
		return b
	},
	"excerpt": func(b []byte, r *rand.Rand) []byte { // later parts first, and a tail of its own
		n := len(b) / 5
		return slices.Concat(b[3*n:4*n], b[n:2*n+7], genRandomBytes(5, 3000))
	},
	"rounded": func(b []byte, r *rand.Rand) []byte { // the last bit of a third of the elements
		b = bytes.Clone(b)
		for i := 0; i+8 <= len(b); i += 8 {
			if r.IntN(3) == 0 {
				b[i] ^= 1
			}
		}
		return b
	},
}

// df136Request is what `zeros3 source put -from` sends for target.
func df136Request(t testing.TB, key string, sp SourceSpec, target []byte) sourceRequest {
	t.Helper()
	req := sourceRequest{Key: key, Source: sp}
	f := filepath.Join(t.TempDir(), "edited")
	df133OK(t, os.WriteFile(f, target, 0o600))
	df133OK(t, req.edit(context.Background(), f))
	if req.SHA256 != hex.EncodeToString(df133Sum(target)) {
		t.Fatal("the client names another object")
	}
	return req
}

// df136Names are sources of every kind of segment: a seekable generator with a header, a table, checkpoints, a container.
var df136Names = []string{"numpy-pcg64-f8", "mesh-xyz-f8", "py-mt-stream-r2", "dump-mixed"}

// Edited versions of described streams live like uploads of the same bytes, at the cost of their edits, over one shared
// source that no object names; it goes with the last of them.
func TestDF136Lifecycle(t *testing.T) {
	packTables = false // as table records "rounded" costs less than its edits have to save (TestDF175TablesBesideEdits)
	t.Cleanup(func() { packTables = true })
	l := newAuthLab(t)
	ps := df133Producers(t)
	bases := map[string][32]byte{}
	logical, wire := 0, 0
	for i, name := range df136Names {
		_, _, all := df133Memory(t, new(ps[name].Source))
		bases[name] = sha256.Sum256(all)
		for j, kind := range []string{"gaps", "rows", "excerpt", "rounded"} {
			key := name + "/" + kind
			data := df136Edits[kind](all, rand.New(rand.NewPCG(uint64(i), uint64(j))))
			req := df136Request(t, key, ps[name].Source, data)
			req.ContentType, req.Metadata = "text/x-made", map[string]string{"k": "v"}
			want := "edited"
			if (i+j)%2 == 1 {
				_, err := l.s.PutObject("b", key, data, req.ContentType, req.Metadata)
				df133OK(t, err)
				req.Adopt, req.ContentType, req.Metadata = true, "", nil
				if df136Retired {
					want = "held"
				}
			}
			resp, err := df133Post(t, l, req)
			df133OK(t, err)
			if resp.Stored != want {
				t.Fatalf("%s: stored as %s (%d of %d bytes), want %s", key, resp.Stored, resp.SourceBytes, len(data), want)
			}
			l.want[key] = data
			man, etag := l.man(key), md5.Sum(data)
			if man.ETag != hex.EncodeToString(etag[:]) || resp.ETag != man.ETag || man.TotalLength != int64(len(data)) || man.ContentType != "text/x-made" || len(man.Metadata) != 1 {
				t.Fatalf("%s: manifest %+v", key, man)
			}
			_, err = l.s.PutObject("b", "ref", data, "", nil)
			df133OK(t, err)
			if !slices.Equal(man.Chunks, l.man("ref").Chunks) {
				t.Fatalf("%s: chunk list differs from an upload's", key)
			}
			if rec, _ := df133Kind(t, l, sha256.Sum256(data)); want == "edited" && (rec == nil || rec.Form != authFormDelta || rec.Depth != 1 || rec.Bases[0].SHA != bases[name]) {
				t.Fatalf("%s: record %+v", key, rec)
			}
			again, err := df133Post(t, l, req) // a repeated declaration finds its record
			df133OK(t, err)
			if !again.Unchanged || again.Stored != "held" || again.VersionID != man.VersionID {
				t.Fatalf("%s: repeated: %+v", key, again)
			}
			logical, wire = logical+len(data), wire+len(req.edits)
		}
		if _, k := df133Kind(t, l, bases[name]); k != repKindSource {
			t.Fatalf("%s: the base is of kind %d", name, k)
		}
	}
	df133OK(t, l.s.DeleteObject("b", "ref"))
	l.exact("declared")
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("reclaimed")
	l.verifyOK("reclaimed")
	n := dirBytes(t, l.dir)
	t.Logf("%d edited bytes: %d sent, %d stored", logical, wire, n)
	if !df136Retired && n > int64(logical)/8 {
		t.Fatalf("%d bytes hold %d edited bytes", n, logical)
	}
	if rep := l.optimize(OptimizePolicy{AuthPolicy: AuthPolicy{AllowRep: true, AllowDelta: true, MaxDepth: 3, Order: "oldest", Apply: true}, Profile: "archive"}); rep.Failed != 0 {
		t.Fatalf("optimize: %d failed", rep.Failed)
	}
	l.reclaim()
	l.exact("optimized")
	l.verifyOK("optimized")
	for _, name := range df136Names {
		for kind := range df136Edits {
			df133OK(t, l.s.DeleteObject("b", name+"/"+kind))
			delete(l.want, name+"/"+kind)
			l.s.maintPruneHistory(0)
			if name == df136Names[0] {
				l.reclaim()
				l.exact("a sibling deleted")
			}
		}
	}
	l.reclaim()
	for name, sum := range bases {
		if rec, _ := df133Kind(t, l, sum); rec != nil {
			t.Errorf("%s: the source outlived its last edited version", name)
		}
	}
	l.verifyOK("emptied")
}

// Edits that do not make the named object, that are no bounded delta over the described source, or that are not worth
// their record, leave ordinary storage as it was.
func TestDF136Refused(t *testing.T) {
	l := newAuthLab(t)
	p := df133Producers(t)["numpy-pcg64-f8"]
	_, _, all := df133Memory(t, &p.Source)
	data := df136Edits["gaps"](all, rand.New(rand.NewPCG(1, 2)))
	l.put("have", data)
	good := df136Request(t, "new", p.Source, data)
	other := good
	other.Source = SourceSpec{Segments: slices.Clone(p.Source.Segments)}
	other.Source.Segments[1].Skip++
	short := good
	short.Source = SourceSpec{Segments: slices.Clone(p.Source.Segments)}
	short.Source.Segments[1].Bytes--
	named, self, cut, junk, long := good, good, good, good, good
	named.SHA256 = strings.Repeat("ab", 32)
	self.SHA256 = p.SHA256
	cut.edits = good.edits[:len(good.edits)-1]
	cut.EditBytes--
	long.edits = append(slices.Clone(good.edits), 0)
	junk.edits, junk.EditBytes = []byte("ZW4\x00"), 4
	adopt := other
	adopt.Key, adopt.Adopt = "have", true
	for what, c := range map[string]struct {
		req  sourceRequest
		code string
	}{
		"other source":           {other, "SourceMismatch"},
		"other source, adopt":    {adopt, "SourceMismatch"},
		"source of another size": {short, "InvalidSource"},
		"another object named":   {named, "SourceMismatch"},
		"the source named":       {self, "InvalidSource"},
		"cut":                    {cut, "InvalidSource"},
		"longer than declared":   {long, "MalformedRequest"},
		"no delta":               {junk, "InvalidSource"},
	} {
		if _, err := df133Post(t, l, c.req); err == nil || !strings.Contains(err.Error(), c.code) {
			t.Errorf("%s: %v, want %s", what, err, c.code)
		}
	}
	// any changed byte of the delta is refused, or is one that changes neither object nor source
	for at := 0; at < len(good.edits); at += 1 + len(good.edits)/60 {
		bad := good
		bad.edits = slices.Clone(good.edits)
		bad.edits[at] ^= 0x41
		if _, err := df133Post(t, l, bad); err == nil || !strings.Contains(err.Error(), "InvalidSource") && !strings.Contains(err.Error(), "SourceMismatch") {
			t.Errorf("a delta with byte %d changed: %v", at, err)
		}
	}
	if _, _, err := l.s.HeadObject("b", "new"); !errors.Is(err, errNoSuchKey) {
		t.Fatalf("a refused declaration published an object: %v", err)
	}
	if rec, _ := df133Kind(t, l, sha256.Sum256(all)); rec != nil {
		t.Fatal("a refused declaration published its base")
	}
	// frames too long to decode for a range
	b, err := mustRecipe(t, &p.Source).build(context.Background())
	df133OK(t, err)
	wp := authWParams(1, b.r.size)
	wp.Window = 2 * srcMaxWindow
	idx, err := dwDcoreBuildWIndex(sourceAt{b}, b.r.size, wp.Anchor, 1, nil)
	df133OK(t, err)
	var big bytes.Buffer
	_, err = dwDcoreWEncode(&big, dwDcore_mem(data), int64(len(data)), sourceAt{b}, b.r.size, idx, wp)
	df133OK(t, err)
	wide := good
	wide.edits, wide.EditBytes = big.Bytes(), int64(big.Len())
	if len(data) <= srcMaxWindow {
		t.Fatal("the fixture has one frame")
	}
	if _, err := df133Post(t, l, wide); err == nil || !strings.Contains(err.Error(), "InvalidSource") {
		t.Errorf("a frame of 2 MiB: %v", err)
	}
	// unrelated bytes over a source: nothing is gained, the object is stored as an upload
	noise := genRandomBytes(77, 1_500_000)
	resp, err := df133Post(t, l, df136Request(t, "noise", p.Source, noise))
	df133OK(t, err)
	if resp.Stored != "ordinary" || resp.SourceBytes != 0 {
		t.Fatalf("unrelated bytes: %+v", resp)
	}
	l.want["noise"] = noise
	if !df136Retired {
		if rec, _ := df133Kind(t, l, sha256.Sum256(noise)); rec != nil {
			t.Fatal("an unprofitable delta was published")
		}
		req := df136Request(t, "noise", p.Source, noise)
		req.Adopt = true
		if resp, err = df133Post(t, l, req); err != nil || resp.Stored != "ordinary" {
			t.Fatalf("unrelated bytes, adopt: %+v %v", resp, err)
		}
	}
	// the unedited stream is a plain declaration
	plain := df136Request(t, "plain", p.Source, all)
	if plain.EditBytes != 0 {
		t.Fatal("edits without a change")
	}
	resp, err = df133Post(t, l, plain)
	df133OK(t, err)
	if resp.Stored != "source" {
		t.Fatalf("the unedited stream: %+v", resp)
	}
	l.want["plain"] = all
	l.exact("refused")
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("reclaimed")
	l.verifyOK("reclaimed")
}

func mustRecipe(t testing.TB, sp *SourceSpec) *srcRecipe {
	t.Helper()
	r, err := sp.recipe()
	df133OK(t, err)
	return r
}

// Content other deltas rest on keeps its record: raising its depth would break them. The declared object is still created.
func TestDF136HeldContent(t *testing.T) {
	l := newAuthLab(t)
	p := df133Producers(t)["numpy-pcg64-f8"]
	_, _, all := df133Memory(t, &p.Source)
	v1 := df136Edits["gaps"](all, rand.New(rand.NewPCG(3, 1)))
	v2 := df136Edits["gaps"](v1, rand.New(rand.NewPCG(3, 2)))
	l.put("v1", v1)
	l.put("v2", v2)
	l.optimize(OptimizePolicy{AuthPolicy: AuthPolicy{AllowDelta: true, MaxDepth: 2, Order: "oldest", Apply: true}, Profile: "archive"})
	before := map[string]*authRecord{}
	pins := 0
	for k, v := range l.want {
		rec, _ := df133Kind(t, l, sha256.Sum256(v))
		if before[k] = rec; rec == nil {
			t.Fatalf("%s has no record", k)
		}
		if rec.Form == authFormPin {
			pins++
		}
	}
	if pins != 1 && !df136Retired {
		t.Fatalf("%d pins", pins)
	}
	for k, v := range map[string][]byte{"v1": v1, "v2": v2} {
		req := df136Request(t, k, p.Source, v)
		req.Adopt = true
		resp, err := df133Post(t, l, req)
		df133OK(t, err)
		req.Adopt, req.Key = false, "copy/"+k
		made, err := df133Post(t, l, req)
		df133OK(t, err)
		l.want[req.Key] = v
		if rec, _ := df133Kind(t, l, sha256.Sum256(v)); resp.Stored != "held" || made.Stored != "held" || !authSameRecord(rec, before[k]) {
			t.Fatalf("%s: %+v %+v, record %+v", k, resp, made, rec)
		}
	}
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("held")
	l.verifyOK("held")
}

// A crash at any commit point leaves the key absent, nothing that gc keeps, and a store where the retry works.
func TestDF136Crash(t *testing.T) {
	p := df133Producers(t)["py-mt-stream-r2"]
	_, _, all := df133Memory(t, &p.Source)
	data := df136Edits["rows"](all, rand.New(rand.NewPCG(8, 8)))
	req := df136Request(t, "k", p.Source, data)
	want := sha256.Sum256(data)
	for _, c := range []struct {
		hook string
		nth  int
	}{{hookAuthAfterFormat, 1}, {hookAuthPublished, 1}, {hookAuthBeforeWrite, 2}, {hookAuthPublished, 2}, {hookPublicationPrepared, 1}, {hookAfterManifestPublished, 1}} {
		t.Run(fmt.Sprint(c.hook, c.nth), func(t *testing.T) {
			l := newAuthLab(t)
			left := c.nth
			func() {
				defer func() { recover() }()
				withTestHook(t, func(at string) {
					if at == c.hook {
						if left--; left == 0 {
							panic(simulatedCrash{at})
						}
					}
				})
				obj, err := l.s.declareEdited(context.Background(), &req.Source, req.edits, want, false)
				df133OK(t, err)
				man := buildManifestV1FromRefs(obj.chunks, obj.size, want, hex.EncodeToString(obj.md5[:]), "", nil)
				_, _, err = l.s.publish(publicationIntent{bucket: "b", key: "k", man: man, idempotent: true})
				df133OK(t, err)
			}()
			testHook = nil
			if left > 0 {
				t.Fatal("the hook is not on this path")
			}
			l.close()
			l.open()
			if _, _, err := l.s.HeadObject("b", "k"); !errors.Is(err, errNoSuchKey) {
				t.Fatalf("visible after the crash: %v", err)
			}
			l.reclaim()
			l.verifyOK("after crash")
			for _, sum := range [][32]byte{want, sha256.Sum256(all)} {
				if rec, _ := df133Kind(t, l, sum); rec != nil {
					t.Fatal("gc kept an unnamed record")
				}
			}
			_, err := df133Post(t, l, req)
			df133OK(t, err)
			l.want["k"] = data
			l.exact("retried")
			l.want = map[string][]byte{}
		})
	}
}

// Declarations of versions over one source race with each other, with deletions and with online maintenance.
func TestDF136Concurrent(t *testing.T) {
	l := newAuthLab(t)
	p := df133Producers(t)["dump-mixed"]
	_, _, all := df133Memory(t, &p.Source)
	var reqs []sourceRequest
	for i := range 6 {
		data := df136Edits["gaps"](all, rand.New(rand.NewPCG(6, uint64(i%4)))) // two contents twice
		key := fmt.Sprint("v", i)
		reqs = append(reqs, df136Request(t, key, p.Source, data))
		l.want[key] = data
	}
	stop := make(chan struct{})
	var bg, wg sync.WaitGroup
	bg.Go(func() {
		for {
			select {
			case <-stop:
				return
			default:
			}
			if _, err := l.s.maintainPass(context.Background(), MaintOptions{}); err != nil {
				t.Errorf("maintenance: %v", err)
				return
			}
		}
	})
	for _, req := range reqs {
		wg.Go(func() {
			for round := range 4 {
				if round > 0 {
					if err := l.s.DeleteObject("b", req.Key); err != nil {
						t.Errorf("%s: %v", req.Key, err)
					}
				}
				r, err := df133Post(t, l, req)
				if err != nil || r.Stored != "edited" && r.Stored != "held" {
					t.Errorf("%s: %+v %v", req.Key, r, err)
				}
			}
		})
	}
	wg.Wait()
	close(stop)
	bg.Wait()
	l.exact("raced")
	l.verifyOK("raced")
	l.s.maintPruneHistory(0)
	l.reclaim()
	l.exact("reclaimed")
	l.verifyOK("reclaimed")
}

// A closure moves the recipe and the edits; chunk transfer, a peer without sources and revert move the bytes.
func TestDF136Transfer(t *testing.T) {
	l := newAuthLab(t)
	ps := df133Producers(t)
	creds := Credentials{AccessKeyID: defaultAccessKeyID, SecretAccessKey: defaultSecretAccessKey}
	for i, name := range df136Names {
		_, _, all := df133Memory(t, new(ps[name].Source))
		data := df136Edits["gaps"](all, rand.New(rand.NewPCG(4, uint64(i))))
		_, err := df133Post(t, l, df136Request(t, name, ps[name].Source, data))
		df133OK(t, err)
		l.want[name] = data
	}
	from := httptest.NewServer(NewServer(l.s, creds, defaultRegion))
	defer from.Close()
	for _, native := range []bool{true, false} {
		dst := newAuthLab(t)
		to := httptest.NewServer(NewServer(dst.s, creds, defaultRegion))
		_, err := replicateNamespace(namespaceReplicateConfig{
			Source: syncClientConfig{Endpoint: from.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
			Dest:   syncClientConfig{Endpoint: to.URL, Bucket: "b", Creds: creds, Region: defaultRegion},
			Out:    io.Discard, Workers: 2, PreferAuthority: native, NativeBatch: true,
		})
		df133OK(t, err)
		to.Close()
		dst.want = l.want
		dst.exact("replicated")
		dst.verifyOK("replicated")
		for name, data := range l.want {
			rec, _ := df133Kind(t, dst, sha256.Sum256(data))
			if got := rec != nil && rec.Form == authFormDelta && len(rec.Bases) == 1 && rec.Bases[0].SHA == df133SHA(t, ps[name].SHA256); got != native && !df136Retired {
				t.Errorf("%s: closure %v, record %+v", name, native, rec)
			}
		}
	}
	sum := sha256.Sum256(l.want[df136Names[0]])
	old := l.s.AuthorityCaps()
	old.Features = slices.DeleteFunc(slices.Clone(old.Features), func(f string) bool { return f == sourceFeature })
	if err := l.s.ExportAuthorityClosureFor(sum, old, nil, io.Discard); err == nil {
		t.Fatal("edits exported without the source to a peer that lacks it")
	}
	df133OK(t, l.s.AuthorityRevert(sum))
	l.reclaim()
	l.exact("reverted")
	l.verifyOK("reverted")
}

// The seeded matcher reconstructs its target and finds in-place edits of a table, which anchors cannot place.
func TestDF136AlignedMatcher(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 36))
	base := make([]byte, 600_000)
	for i := 0; i+12 <= len(base); i += 12 {
		binary.LittleEndian.PutUint32(base[i:], uint32(i/12))
		binary.LittleEndian.PutUint32(base[i+4:], uint32(i/12%100))
	}
	target := bytes.Clone(base)
	for i := 8; i+4 <= len(target); i += 12 {
		binary.LittleEndian.PutUint32(target[i:], r.Uint32())
	}
	lits := map[bool]int64{}
	for _, aligned := range []bool{false, true} {
		for _, tgt := range [][]byte{target, base, base[:5], append(bytes.Clone(base), target[:9999]...), target[7:], genRandomBytes(3, 100_000)} {
			wp := authWParams(2, int64(len(base)))
			wp.Window, wp.Segment, wp.Coded, wp.Resid, wp.Demote = 64<<10, 16<<10, true, true, true
			wp.Aligned, wp.Locality, wp.Anchor.MinCopy = aligned, 32, 4
			idx, err := dwDcoreBuildWIndex(dwDcore_mem(base), int64(len(base)), wp.Anchor, 2, nil)
			df133OK(t, err)
			var b bytes.Buffer
			st, err := dwDcoreWEncode(&b, dwDcore_mem(tgt), int64(len(tgt)), dwDcore_mem(base), int64(len(base)), idx, wp)
			df133OK(t, err)
			if &tgt[0] == &target[0] {
				lits[aligned] = st.LiteralBytes
			}
			w, err := dwDcoreOpenWRecord(bytes.NewReader(b.Bytes()), int64(b.Len()))
			df133OK(t, err)
			var out []byte
			for i := range w.frames {
				dir, err := w.segments(i)
				df133OK(t, err)
				for _, sg := range dir {
					pr, err := w.segmentProgram(sg)
					df133OK(t, err)
					for k := range pr.rel {
						_, n, from, off, data := pr.op(k)
						if from < 0 {
							out = append(out, data...)
							continue
						}
						at := len(out)
						out = append(out, base[off:off+n]...)
						if data != nil {
							addBytes(out[at:], data)
						}
					}
				}
			}
			if !bytes.Equal(out, tgt) {
				t.Fatalf("aligned %v: %d bytes differ", aligned, len(tgt))
			}
		}
	}
	if lits[true] > int64(len(target))/3+1000 || lits[false] < 2*lits[true] {
		t.Fatalf("literal bytes: %v", lits)
	}
}

// An append never takes the number of an existing group while a reader rebuilds the index of the record log.
func TestDF136AppendDuringReload(t *testing.T) {
	l := newAuthLab(t)
	p := df133Producers(t)["numpy-pcg64-f8"]
	_, err := df133Post(t, l, sourceRequest{Key: "k", SHA256: p.SHA256, Source: p.Source})
	df133OK(t, err)
	if !l.s.agOn() || !l.s.agHasGroups() {
		t.Fatal("no grouped record")
	}
	path := l.s.agPath(1)
	before, err := os.ReadFile(path)
	df133OK(t, err)
	x := &l.s.auth.ag
	x.mu.Lock()
	x.reset() // what a reload that failed leaves
	x.mu.Unlock()
	if g, err := l.s.agActive(); err == nil {
		t.Errorf("append to group %d of an unread log", g.seq)
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(before, after) {
		t.Fatalf("the first group was replaced (%v)", err)
	}
	_, _, l.want["k"] = df133Memory(t, &p.Source)
	l.exact("reloaded")
	l.put("other", genRandomBytes(1, 300_000))
	l.verifyOK("reloaded")
}
