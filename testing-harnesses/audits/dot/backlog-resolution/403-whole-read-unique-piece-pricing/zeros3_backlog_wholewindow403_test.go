package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
	"time"
)

func ww403Put(t *testing.T, s *Store, key string, p []byte) *servedManifest {
	t.Helper()
	done := s.beginOp()
	defer done()
	ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p))})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{}); e != nil {
		t.Fatal(e)
	}
	_, m, e := s.headServed("b", key)
	if e != nil {
		t.Fatal(e)
	}
	m, e = s.listWhole(m)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func ww403Measure(t *testing.T, s *Store, name string, a, b []byte, pin *authRecord) {
	t.Helper()
	ww403Put(t, s, name, b)
	wp := authWParams(2, int64(len(a)))
	wp.Coded, wp.Resid, wp.Demote = true, true, true
	idx, e := dwDcoreBuildWIndex(bytes.NewReader(a), int64(len(a)), wp.Anchor, wp.Workers, &pin.SHA)
	if e != nil {
		t.Fatal(e)
	}
	pw := s.newAuthPieceWriter()
	defer pw.abort()
	at := time.Now()
	_, e = dwDcoreWEncode(pw, bytes.NewReader(b), int64(len(b)), bytes.NewReader(a), int64(len(a)), idx, wp)
	if e != nil {
		t.Fatal(e)
	}
	own, e := pw.finish()
	if e != nil {
		t.Fatal(e)
	}
	encode := time.Since(at)
	rec := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Depth: 1, Form: authFormDelta, Bases: []xdBaseRef{{pin.SHA, pin.Size}}, Pieces: own}
	if _, _, e = s.authProve(rec, 0); e != nil {
		t.Fatal("exact native proof", e)
	}
	if e = s.authPublish(rec); e != nil {
		t.Fatal(e)
	}
	blob, e := s.authRecordBlob(rec)
	if e != nil {
		t.Fatal(e)
	}
	// Direct native layout from actual persisted body, not an assumed COPY
	// schedule or a replacement of the actual verified reader.
	g := &rgGraph{s: s, cid: map[[32]byte]int32{}, model: rgDefaultModel}
	comp := func(p authPiece) int32 {
		if id, ok := g.cid[p.SHA]; ok {
			return id
		}
		id := int32(len(g.clen))
		g.cid[p.SHA] = id
		g.csha = append(g.csha, p.SHA)
		g.clen = append(g.clen, p.Len)
		g.cprog = append(g.cprog, 0)
		g.craw = append(g.craw, true)
		g.cphys = append(g.cphys, p.Len)
		return id
	}
	base := &rgOpt{kind: rgKeep, chunky: true}
	var off int64
	for i, p := range pin.Pieces {
		base.pieces = append(base.pieces, comp(p))
		base.units = append(base.units, rgUnit{off, off + p.Len, int32(i), int32(i + 1)})
		off += p.Len
	}
	target := &rgOpt{kind: rgKeep, bases: []int32{0}}
	for _, p := range own {
		target.pieces = append(target.pieces, comp(p))
	}
	if e = g.layoutDelta(target, blob, int64(len(b)), nil); e != nil {
		t.Fatal(e)
	}
	g.nodes = []*rgNode{{sha: pin.SHA, size: pin.Size, live: true, opts: []*rgOpt{base}}, {sha: rec.SHA, size: rec.Size, live: true, opts: []*rgOpt{target}}}
	eval := &rgEval{g: g, sel: []int32{0, 0}}
	touch := newRGTouch()
	touch.whole = true
	g.touch(eval, 1, 0, rec.Size, touch, 0)
	wholeSet := map[[32]byte]int64{}
	var wholeBytes, windowBytes, windowRecords int64
	for _, id := range touch.keys {
		wholeSet[g.csha[id]] = g.clen[id]
		wholeBytes += g.clen[id]
	}
	for from := int64(0); from < rec.Size; from += authLongWindow {
		touch.reset()
		touch.whole = true
		g.touch(eval, 1, from, min(rec.Size, from+authLongWindow), touch, 0)
		for _, id := range touch.keys {
			windowBytes += g.clen[id]
			windowRecords++
		}
	}
	runtime.GC()
	var m0, m1 runtime.MemStats
	runtime.ReadMemStats(&m0)
	c := s.newAuthCtx()
	c.cc = nil
	c.ranged = true
	c.fan = true
	var mu sync.Mutex
	actual := map[[32]byte]int64{}
	var actualBytes, actualReads int64
	c.trace = func(kind byte, sum [32]byte, _ int64, n int64) {
		if kind == 'c' {
			mu.Lock()
			actual[sum] += n
			actualBytes += n
			actualReads++
			mu.Unlock()
		}
	}
	body, _, e := c.body(rec.SHA, rec.Size, 0)
	if e != nil {
		t.Fatal(e)
	}
	rd := &authObjReader{ctx: c, body: body, off: 0, end: rec.Size - 1, whole: true, want: rec.SHA, h: sha256.New(), x: &authLong{c: c, top: body}, overlap: true}
	at = time.Now()
	var n int
	for {
		p, e := rd.next()
		if len(p) > len(b)-n || !bytes.Equal(p, b[n:n+len(p)]) {
			rd.close()
			t.Fatal("native long exact", n, e)
		}
		n += len(p)
		if e == io.EOF {
			break
		}
		if e != nil {
			rd.close()
			t.Fatal("native long read", e)
		}
	}
	rd.close()
	wall := time.Since(at)
	runtime.ReadMemStats(&m1)
	if n != len(b) {
		t.Fatal("native whole length", n)
	}
	var extra, missing int
	for sum := range actual {
		if _, ok := wholeSet[sum]; !ok {
			extra++
		}
	}
	for sum := range wholeSet {
		if _, ok := actual[sum]; !ok {
			missing++
		}
	}
	t.Logf("family=%s native_target=%d native_program=%d encode=%v whole_unique_records=%d whole_unique_bytes=%d window_repeated_records=%d window_repeated_bytes=%d actual_native_piece_reads=%d actual_native_piece_bytes=%d actual_unique=%d graph_extra=%d graph_missing=%d whole_wall=%v allocated=%d", name, len(b), len(blob), encode, len(wholeSet), wholeBytes, windowRecords, windowBytes, actualReads, actualBytes, len(actual), extra, missing, wall, m1.TotalAlloc-m0.TotalAlloc)
}
func TestBacklogWholeWindow403(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	paths := []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3", "exe71/410606201f1b97f87b007ecedd0cd6629031b185/zeros3", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"}
	var a []byte
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			t.Fatal(e)
		}
		a = append(a, b...)
	}
	p, e := os.ReadFile("/tmp/zs283-corpus/versioned-l1.pack")
	if e != nil {
		t.Fatal(e)
	}
	a = append(a, p...)
	if len(a) < 100<<20 {
		p, e = os.ReadFile("/tmp/zs283-corpus/hiredis-l1.pack")
		if e != nil {
			t.Fatal(e)
		}
		a = append(a, p...)
	}
	if len(a) < 100<<20 {
		t.Fatal("authentic assembled source too small", len(a))
	}
	a = a[:100<<20]
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	sm := ww403Put(t, s, "base", a)
	pin := &authRecord{SHA: sha256.Sum256(a), Size: int64(len(a)), Gen: 1, Form: authFormPin}
	for i := range sm.chunkCount() {
		pin.Pieces = append(pin.Pieces, authPiece{sm.sum(i), sm.length(i)})
	}
	if e = s.authPublish(pin); e != nil {
		t.Fatal(e)
	}
	// Real bytes assembled into a controlled large chronological-edits fixture.
	b := bytes.Clone(a)
	later, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for i := 1; i <= 12; i++ {
		off := i * (len(b) / 14)
		copy(b[off:off+64<<10], later[i*64<<10:(i+1)*64<<10])
	}
	ww403Measure(t, s, "assembled-edits", a, b, pin)
	// Held-out controlled base-spread: actual source sections permuted and
	// some reused in distant output windows, exact native encoder selects COPYs.
	const block = 1 << 20
	for i := 0; i < len(b)/block; i++ {
		j := (i * 37) % 100
		if i%5 == 0 {
			j = (i * 13) % 16
		}
		copy(b[i*block:(i+1)*block], a[j*block:(j+1)*block])
	}
	ww403Measure(t, s, "controlled-spread", a, b, pin)
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal(e, vr.Issues)
	}
}
