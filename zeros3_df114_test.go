package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// df114GemLike is a tar whose members are a small text file, a compressed stream (a gem's data.tar.gz shape) and a
// checksum file.
func df114GemLike(t testing.TB, inner string) []byte {
	z, err := os.ReadFile(filepath.Join("testing-harnesses/testdata/b2-seek", inner))
	mustOKTB(t, err)
	var b bytes.Buffer
	tw := tar.NewWriter(&b)
	for _, m := range []struct {
		name string
		data []byte
	}{{"metadata", bytes.Repeat([]byte("name: df114\nversion: 1\n"), 300)}, {"data." + inner, z}, {"checksums", bytes.Repeat([]byte("sha256 0123456789abcdef\n"), 100)}} {
		mustOKTB(t, tw.WriteHeader(&tar.Header{Name: m.name, Mode: 0o644, Size: int64(len(m.data))}))
		_, err := tw.Write(m.data)
		mustOKTB(t, err)
	}
	mustOKTB(t, tw.Close())
	return b.Bytes()
}

// TestDF114ConcatComposedRanges: a range of a concat whose overlapped member is a nested gzip or zstd stream is
// composed through the child's own seek index (DF114 records it at any depth): a 4 KiB read decodes a few units,
// not the stream, and every range (member edges, single bytes, long spans, the whole object) is exact.
func TestDF114ConcatComposedRanges(t *testing.T) {
	for _, inner := range []string{"text.l6.gz", "text.l3.zst"} {
		l := newAuthLab(t)
		data := df114GemLike(t, inner)
		l.put("gem", data)
		root, _, err := l.s.repConstructAt(l.man("gem"), nil, nil, 0, true)
		mustOK(t, err)
		src := l.s.newRepSource(root.Descs, nil)
		env := &repEnv{Src: src, Limits: repProdLimits}
		call, err := env.open(root.Rep)
		mustOK(t, err)
		var codec *repObject
		for _, m := range call.Rep.Members {
			if m.Role == repDerived {
				c, err := env.loadRep(m.Child)
				mustOK(t, err)
				if c.Kind == repKindGzip || c.Kind == repKindZstd {
					codec = c
				}
			}
		}
		if call.Rep.Kind != repKindConcat || codec == nil {
			t.Fatalf("%s: fixture built kind %d without a nested codec child", inner, call.Rep.Kind)
		}
		cc := env.call([32]byte{1}, codec, 2, nil, nil)
		if sk, err := repSeekerOf(cc); err != nil || sk == nil {
			t.Fatalf("%s: nested codec child carries no seek index: %v", inner, err)
		}
		src.close()
		size := int64(len(data))
		offs := []int64{0, 511, 512, 513, 1023, 1024, size - 1, size - 4096, size - 1100}
		for o := int64(0); o < size; o += 3001 {
			offs = append(offs, o)
		}
		for i, off := range offs {
			n := min([]int64{1, 9, 4096, 70000, 300000}[i%5], size-off)
			got, err := seekRead(t, l.s, root, off, n)
			if err != nil || !bytes.Equal(got, data[off:off+n]) {
				t.Fatalf("%s range %d+%d: %v (%d bytes)", inner, off, n, err, len(got))
			}
		}
		var tr repCodecTrace
		repSourceObserver = func(_ repReadStats, cw repCodecTrace) { tr.Units += cw.Units; tr.PlainBytes += cw.PlainBytes }
		_, err = seekRead(t, l.s, root, size/2, 4096)
		repSourceObserver = nil
		mustOK(t, err)
		if tr.PlainBytes > 3<<20 || tr.Units > 16 {
			t.Fatalf("%s: a 4 KiB read decoded %d units and %d plaintext bytes", inner, tr.Units, tr.PlainBytes)
		}
		if got, err := seekRead(t, l.s, root, 0, size); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("%s whole: %v", inner, err)
		}
	}
}

// df114Graph is an in-memory composition: a root concat of a stored part and a framed derived concat (prefix,
// a concat of a stored part and a nested concat, zero padding); it returns the root and its exact bytes.
func df114Graph() (*repMem, [32]byte, []byte, [32]byte) {
	src := newRepMem()
	r := rand.New(rand.NewPCG(114, 1))
	part := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.IntN(256))
		}
		return b
	}
	a, b, c, d := part(700), part(1300), part(257), part(900)
	inner, innerData := src.concatOf(c, d)
	midData := append(append([]byte(nil), b...), innerData...)
	midID := src.putRep(&repObject{Kind: repKindConcat, Size: int64(len(midData)), Members: []repMember{
		{Role: repStored, SHA: src.put(b), Size: int64(len(b))},
		{Role: repDerived, Child: inner, SHA: sha256.Sum256(innerData), Size: int64(len(innerData))},
	}})
	prefix, zeros := []byte("PFX-0123456789"), 37
	framed := append(append(append([]byte(nil), prefix...), midData...), make([]byte, zeros)...)
	want := append(append([]byte(nil), a...), framed...)
	root := src.putRep(&repObject{Kind: repKindConcat, Size: int64(len(want)), Members: []repMember{
		{Role: repStored, SHA: src.put(a), Size: int64(len(a))},
		{Role: repDerived, Child: midID, SHA: sha256.Sum256(framed), Size: int64(len(framed)), Frame: repFrame{Prefix: prefix, Zeros: zeros}},
	}})
	return src, root, want, midID
}

func df114Range(t *testing.T, env *repEnv, root [32]byte, off, n int64) ([]byte, error) {
	t.Helper()
	call, err := env.open(root)
	if err != nil {
		return nil, err
	}
	read, err := repRangeReader(call, off, n)
	if err != nil {
		return nil, err
	}
	if read == nil {
		return nil, errRepUnsupported
	}
	var out bytes.Buffer
	err = read(&out)
	return out.Bytes(), err
}

// TestDF114ComposedGeometry: every range of a framed, nested composition (prefix bytes, nested concats, zero padding,
// every boundary) equals the whole reconstruction; a range outside a branch never loads it; damaged, missing,
// mis-sized, cyclic and over-budget graphs fail at planning or before writing, never with other bytes.
func TestDF114ComposedGeometry(t *testing.T) {
	src, root, want, mid := df114Graph()
	env := &repEnv{Src: src, Limits: repProdLimits}
	var whole bytes.Buffer
	n, sum, err := env.reconstruct(root, &whole)
	mustOK(t, err)
	if n != int64(len(want)) || sum != sha256.Sum256(want) || !bytes.Equal(whole.Bytes(), want) {
		t.Fatal("fixture: the whole reconstruction differs")
	}
	size := int64(len(want))
	for off := int64(0); off < size; off += 7 {
		for _, k := range []int64{1, 2, 13, 256, 1500, size} {
			k = min(k, size-off)
			got, err := df114Range(t, env, root, off, k)
			if err != nil || !bytes.Equal(got, want[off:off+k]) {
				t.Fatalf("range %d+%d: %v", off, k, err)
			}
		}
	}
	// a range inside the first stored part never touches the framed branch
	clear(src.seen)
	if got, err := df114Range(t, env, root, 10, 100); err != nil || !bytes.Equal(got, want[10:110]) || src.seen[mid] {
		t.Fatalf("disjoint range: %v (loaded the framed branch: %v)", err, src.seen[mid])
	}
	// a range inside the prefix or the padding loads the child (geometry check) but decodes nothing of it
	if got, err := df114Range(t, env, root, 700, 14); err != nil || !bytes.Equal(got, want[700:714]) {
		t.Fatalf("prefix range: %v", err)
	}
	if got, err := df114Range(t, env, root, size-37, 37); err != nil || !bytes.Equal(got, want[size-37:]) {
		t.Fatalf("padding range: %v", err)
	}
	// mis-sized frame: prefix + child + zeros must equal the member
	bad, _ := unmarshalRep(src.objs[root], repProdLimits)
	bad.Members[1].Frame.Zeros++ // prefix + child + zeros now exceeds the member by one
	badID := src.putRep(bad)
	if _, err := df114Range(t, env, badID, 690, 30); !errors.Is(err, errRepMismatch) {
		t.Fatalf("mis-sized frame: %v", err)
	}
	// a cycle through a derived child fails at planning
	cyc := &repObject{Kind: repKindConcat, Size: 4, Members: []repMember{{Role: repStored, SHA: src.put([]byte("abcd")), Size: 4}}}
	cycID := src.putRep(cyc)
	self := &repObject{Kind: repKindConcat, Size: 8, Members: []repMember{{Role: repStored, SHA: src.put([]byte("abcd")), Size: 4}, {Role: repDerived, Child: cycID, Size: 4}}}
	selfID := src.putRep(self)
	call, err := env.open(selfID)
	mustOK(t, err)
	call.path = append(call.path, cycID) // the child is already an ancestor
	if _, err := concatTreeRangeReader(call, 2, 4); !errors.Is(err, errRepCycle) {
		t.Fatalf("cycle: %v", err)
	}
	// the shared work budget bounds every level: a call whose budget is spent plans nothing
	call, err = env.open(root)
	mustOK(t, err)
	call.work = &repDecodeWork{maxBytes: 100}
	if _, err := concatTreeRangeReader(call, 0, size); !errors.Is(err, errRepLimit) {
		t.Fatalf("budget: %v", err)
	}
	// a missing nested branch fails at planning; a damaged leaf fails before writing its bytes
	saved := src.objs[mid]
	delete(src.objs, mid)
	if _, err := df114Range(t, env, root, 800, 10); !errors.Is(err, errRepMissing) {
		t.Fatalf("missing branch: %v", err)
	}
	src.objs[mid] = saved
	leaf := sha256.Sum256(want[714+1300+257 : 714+1300+257+900])
	src.objs[leaf][3] ^= 1
	call, err = env.open(root)
	mustOK(t, err)
	read, err := repRangeReader(call, 714+1300+257+10, 20)
	mustOK(t, err)
	var out bytes.Buffer
	if err := read(&out); !errors.Is(err, errRepMismatch) || out.Len() != 0 {
		t.Fatalf("damaged leaf produced %d bytes: %v", out.Len(), err)
	}
}

// TestDF114ComposedDecline: a concat whose overlapped child has no range reader (a nested gzip built without a seek
// index) returns no reader for ranges over that child, so the store serves them by whole reconstruction, exactly;
// ranges over its stored members are still composed.
func TestDF114ComposedDecline(t *testing.T) {
	l := newAuthLab(t)
	data := df114GemLike(t, "text.l6.gz")
	l.put("gem", data)
	root, _, err := l.s.repConstructAt(l.man("gem"), nil, nil, 0, false)
	mustOK(t, err)
	src := l.s.newRepSource(root.Descs, nil)
	defer src.close()
	env := &repEnv{Src: src, Limits: repProdLimits}
	call, err := env.open(root.Rep)
	mustOK(t, err)
	if call.Rep.Kind != repKindConcat {
		t.Fatalf("fixture built kind %d", call.Rep.Kind)
	}
	var pos, gzAt, gzLen int64 = 0, -1, 0
	for _, m := range call.Rep.Members {
		if m.Role == repDerived {
			if c, err := env.loadRep(m.Child); err == nil && c.Kind == repKindGzip {
				gzAt, gzLen = pos+int64(len(m.Frame.Prefix)), c.Size
			}
		}
		pos += m.Size
	}
	if gzAt < 0 {
		t.Fatal("no nested gzip child")
	}
	if read, err := concatTreeRangeReader(call, gzAt+gzLen/2, 4096); err != nil || read != nil {
		t.Fatalf("a range over a child without a range reader was planned: %v", err)
	}
	if read, err := concatTreeRangeReader(call, 0, 100); err != nil || read == nil {
		t.Fatalf("a range over the stored header was not planned: %v", err)
	}
	size := int64(len(data))
	for _, q := range [][2]int64{{0, 100}, {size - 50, 50}} {
		got, err := seekRead(t, l.s, root, q[0], q[1])
		if err != nil || !bytes.Equal(got, data[q[0]:q[0]+q[1]]) {
			t.Fatalf("range %d+%d: %v", q[0], q[1], err)
		}
	}
	// over the gzip child the representation offers no reader: the caller keeps its whole path (CDC or rebuild)
	if rd, err := l.s.repOpenRootReader(root, byteRange{gzAt + gzLen/2, gzAt + gzLen/2 + 4095}); err != nil || rd != nil {
		t.Fatalf("a declined range opened a reader: %v", err)
	}
	if got := l.read("gem", byteRange{gzAt + gzLen/2, gzAt + gzLen/2 + 4095}); !bytes.Equal(got, data[gzAt+gzLen/2:gzAt+gzLen/2+4096]) {
		t.Fatal("the store's read over the declined range differs")
	}
}

// FuzzDF114ConcatRange: composed ranges of the gem-like gzip fixture at arbitrary offsets and lengths are exact.
func FuzzDF114ConcatRange(f *testing.F) {
	f.Add(uint32(0), uint32(4096))
	f.Add(uint32(6000), uint32(70000))
	l := newAuthLab(f)
	data := df114GemLike(f, "text.l6.gz")
	l.put("gem", data)
	root, _, err := l.s.repConstructAt(l.man("gem"), nil, nil, 0, true)
	mustOKTB(f, err)
	f.Fuzz(func(t *testing.T, off, n uint32) {
		size := int64(len(data))
		o := int64(off) % size
		k := 1 + int64(n)%min(size-o, 400000)
		got, err := seekRead(t, l.s, root, o, k)
		if err != nil || !bytes.Equal(got, data[o:o+k]) {
			t.Fatalf("range %d+%d: %v", o, k, err)
		}
	})
}

// TestAuthorityDF114ComposedLifecycle (native authority suite: it forces reps over CDC-held objects): gem-like
// objects published as concat representations over nested seekable gzip/zstd children serve ranges by composition
// (no whole rebuild), exactly, through migration, reclaim, reopen, deep verify, native transfer (refused to a peer
// without the seek feature), deletion of a sibling sharing components, and a replan.
func TestAuthorityDF114ComposedLifecycle(t *testing.T) {
	l := newAuthLab(t)
	for _, inner := range []string{"text.l6.gz", "text.l9.gz", "text.l3.zst"} {
		l.put("gem-"+inner, df114GemLike(t, inner))
	}
	rep := l.migrate(AuthPolicy{AllowRep: true, MinSaving: -100})
	forms := map[string]int{}
	for _, p := range rep.Plans {
		forms[p.Form]++
	}
	if forms["rep"] != 3 {
		t.Fatalf("forced migration forms %v", forms)
	}
	nested := 0
	for k := range l.want {
		rec, err := l.s.authLoad(sha256.Sum256(l.want[k]))
		mustOK(t, err)
		if rec == nil || rec.Form != authFormRep {
			t.Fatalf("%s: not a representation", k)
		}
		if segs := l.s.concatCodecSegs(rec.Root, nil); len(segs) > 0 {
			nested++
		}
	}
	if nested != 3 {
		t.Fatalf("%d of 3 representations reach a nested codec child", nested)
	}
	if !slices.Contains(l.s.formatSnapshot().Features, authSeekFeature) {
		t.Fatal("seek feature not raised for nested seek indexes")
	}
	ranges := func(stage string) {
		t.Helper()
		whole0, range0 := l.s.rep.reads.Load(), l.s.rep.rangeReads.Load()
		for k, want := range l.want {
			r := rand.New(rand.NewPCG(114, uint64(len(k))))
			for range 25 {
				a := int64(r.IntN(len(want)))
				n := min(int64(1+r.IntN(9000)), int64(len(want))-a)
				if got := l.read(k, byteRange{a, a + n - 1}); !bytes.Equal(got, want[a:a+n]) {
					t.Fatalf("%s: %s %d+%d differs", stage, k, a, n)
				}
			}
		}
		if w, r := l.s.rep.reads.Load()-whole0, l.s.rep.rangeReads.Load()-range0; w != 0 || r != int64(25*len(l.want)) {
			t.Fatalf("%s: %d whole reconstructions and %d composed range reads for %d ranges", stage, w, r, 25*len(l.want))
		}
	}
	l.exact("migrated")
	ranges("migrated")
	l.reclaim()
	l.close()
	l.open()
	l.exact("reopened")
	ranges("reopened")
	l.verifyOK("reopened")
	// transfer: native to a peer with the seek feature, refused to one without it
	key := "gem-text.l6.gz"
	sum := sha256.Sum256(l.want[key])
	var wire bytes.Buffer
	mustOK(t, l.s.ExportAuthorityClosureFor(sum, l.s.AuthorityCaps(), nil, &wire))
	noSeek := l.s.AuthorityCaps()
	noSeek.Features = slices.DeleteFunc(slices.Clone(noSeek.Features), func(f string) bool { return f == authSeekFeature })
	if err := l.s.ExportAuthorityClosureFor(sum, noSeek, nil, io.Discard); err == nil {
		t.Fatal("a nested seek closure exported to a peer without the seek feature")
	}
	dst := newAuthLab(t)
	mustOK(t, dst.s.ImportAuthorityClosure(bytes.NewReader(wire.Bytes())))
	dst.put(key, l.want[key])
	dst.exact("imported")
	if got := dst.read(key, byteRange{2000, 6095}); !bytes.Equal(got, l.want[key][2000:6096]) {
		t.Fatal("imported range differs")
	}
	dst.verifyOK("imported")
	dst.close()
	// delete a sibling (shared tar members), reclaim, replan with the default optimizer: survivors stay exact
	mustOK(t, l.s.DeleteObject("b", "gem-text.l9.gz"))
	delete(l.want, "gem-text.l9.gz")
	l.reclaim()
	l.exact("deleted")
	ranges("deleted")
	if rep := l.optimize(defaultServeOptimizePolicy()); rep.Failed != 0 {
		t.Fatalf("replan: %d failed", rep.Failed)
	}
	l.exact("replanned")
	l.verifyOK("replanned")
	l.close()
	l.open()
	l.exact("reopened after replan")
}

// TestDF114ConcatReadPrice: the read model sees a concat representation's nested codec children at their output
// spans: a sparse read over one pays its restart, a read beside it pays nothing, a whole read pays every child
// whole (before DF114 a concat option replayed nothing in the model while every read rebuilt the object).
func TestDF114ConcatReadPrice(t *testing.T) {
	l := newAuthLab(t)
	data := df114GemLike(t, "text.l6.gz")
	l.put("gem", data)
	root, _, err := l.s.repConstructAt(l.man("gem"), nil, nil, 0, true)
	mustOK(t, err)
	segs := l.s.concatCodecSegs(root, nil)
	if len(segs) != 1 || segs[0].codec != rgReplayGzip {
		t.Fatalf("segments %+v", segs)
	}
	sg := segs[0]
	gz, err := os.ReadFile("testing-harnesses/testdata/b2-seek/text.l6.gz")
	mustOK(t, err)
	if sg.outLen != int64(len(gz)) || !bytes.Equal(data[sg.out:sg.out+sg.outLen], gz) {
		t.Fatalf("segment [%d,+%d) is not the gzip member", sg.out, sg.outLen)
	}
	c := rgReplayCost[rgReplayGzip]
	if us := rgCodecSegsUS(segs, sg.out+100, sg.out+4196, false); us != c.Fixed+c.Byte*4096 {
		t.Fatalf("sparse price %.0f", us)
	}
	if us := rgCodecSegsUS(segs, 0, 512, false); us != 0 {
		t.Fatalf("a read beside the child is priced %.0f", us)
	}
	if us := rgCodecSegsUS(segs, 0, int64(len(data)), true); us != c.Whole*float64(sg.outLen) {
		t.Fatalf("whole price %.0f", us)
	}
}

type df114CountAt struct {
	b           []byte
	loads, read int64
}

func (c *df114CountAt) ReadAt(p []byte, off int64) (int, error) {
	c.loads++
	c.read += int64(len(p))
	return copy(p, c.b[off:]), nil
}

// TestDF114ZipAheadCover: a batch's window holds its whole plaintext span, so its entries, read in any order,
// load the body once; a later batch loads exactly its own span; reads stay exact and bounded.
func TestDF114ZipAheadCover(t *testing.T) {
	src := &df114CountAt{b: make([]byte, 40<<20)}
	for i := range src.b {
		src.b[i] = byte(i * 7)
	}
	z := &zipAhead{ra: src, size: int64(len(src.b))}
	if err := z.cover(1<<20, 15<<20); err != nil {
		t.Fatal(err)
	}
	p := make([]byte, 64<<10)
	for _, off := range []int64{15<<20 - 64<<10, 1 << 20, 9 << 20, 2<<20 + 5} { // concurrent entries' order
		if n, err := z.ReadAt(p, off); err != nil || n != len(p) || !bytes.Equal(p, src.b[off:off+int64(len(p))]) {
			t.Fatalf("read at %d: n=%d err=%v", off, n, err)
		}
	}
	if src.loads != 1 || src.read != 14<<20 {
		t.Fatalf("first batch: loads=%d read=%d, want one load of its 14 MiB span", src.loads, src.read)
	}
	if err := z.cover(15<<20, 26<<20); err != nil || src.loads != 2 || src.read != 25<<20 {
		t.Fatalf("second batch: err=%v loads=%d read=%d", err, src.loads, src.read)
	}
	if err := z.cover(16<<20, 20<<20); err != nil || src.loads != 2 { // already held
		t.Fatalf("held span reloaded: err=%v loads=%d", err, src.loads)
	}
	if err := z.cover(30<<20, 80<<20); err != nil || src.read != 25<<20+10<<20 { // clipped to the body
		t.Fatalf("clipped cover: err=%v read=%d", err, src.read)
	}
	if _, err := z.ReadAt(p, 40<<20-1); err == nil {
		t.Fatal("read past the plaintext accepted")
	}
}
