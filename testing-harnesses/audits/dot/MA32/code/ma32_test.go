package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"testing"
)

type ma32Reads struct {
	io.ReaderAt
	calls, bytes int
}

func (r *ma32Reads) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	r.bytes += len(p)
	return r.ReaderAt.ReadAt(p, off)
}

func ma32RawUnsupported() []byte {
	p := make([]byte, 64<<10)
	copy(p, "ordinary opaque content fixture")
	return p
}
func ma32Man(p []byte) manifestV1 {
	h := sha256.Sum256(p)
	return manifestV1{ManifestUUID: "00000000-0000-7000-8000-000000000032", ObjectSHA256: fmt.Sprintf("%x", h), TotalLength: int64(len(p))}
}
func ma32Tar(t testing.TB) []byte {
	t.Helper()
	makeBody := func(seed int64, n int) []byte {
		p := make([]byte, n)
		rand.New(rand.NewSource(seed)).Read(p)
		copy(p, "opaque - not another format")
		return p
	}
	return repTestTar(t, map[string][]byte{"a.dat": makeBody(3321, 884224), "b.dat": makeBody(3322, 688128), "c.dat": makeBody(3323, 351232)}, []string{"a.dat", "b.dat", "c.dat"})
}
func TestMA32ProbeAndDormantTransition(t *testing.T) {
	l := newRepLab(t, repModeOff)
	raw := ma32RawUnsupported()
	r := &ma32Reads{ReaderAt: bytes.NewReader(raw)}
	if _, _, err := l.s.repConstructMem(ma32Man(raw), r, nil, 0, false, map[[32]byte][]byte{}); !errors.Is(err, errRepUnsupported) {
		t.Fatalf("reject opaque input: %v", err)
	}
	t.Logf("MA32READS opaque calls=%d requested=%d", r.calls, r.bytes)
	l.put("ordinary", raw)
	m := ma32Tar(t)
	l.put("later", m)
	e, man := l.manifest("later")
	var z reachabilityResult
	rc := l.s.newRepReachCtx(&z)
	if rc.closureOf(e.manifestUUID, man) != nil || z.RepRoots != 0 {
		t.Fatal("dormant store holding no rep root was counted")
	}
	t.Logf("MA32DORMANT past_misses=%d", len(rc.byUUID))
	l.s.setRepMode(repModePrefer)
	l.put("now", m)
	e, man = l.manifest("now")
	if home := rc.closureOf(e.manifestUUID, man); home == nil || z.RepRoots != 1 || z.RepChunkBytes == 0 {
		t.Fatal("valid newly published root not counted")
	}
	l.exact("successfully published after a dormant reachability probe")
}
func TestMA32NativeRangeAndClosure(t *testing.T) {
	l := newRepLab(t, repModePrefer)
	raw := ma32Tar(t)
	l.put("tar", raw)
	l.put("snap", repTestMerkleSnapshot(1, repTestKeys(1812, 932), nil))
	p := sha256.Sum256(raw)
	e, man := l.manifest("tar")
	rt := repMustRoot(t, l.s, e.manifestUUID)
	if rt.ObjSHA != p || len(rt.Descs) < 2 {
		t.Fatalf("test did not produce multiple virtual objects: %d", len(rt.Descs))
	}
	cl, err := l.s.repClosureOf(rt)
	if err != nil {
		t.Fatal(err)
	}
	reach := l.reach()
	t.Logf("MA32EXACT reach RepRoots=%d RepObjects=%d RepComponents=%d RepLogicalBytes=%d RepChunkCount=%d RepChunkBytes=%d directClosure=%d",
		reach.RepRoots, reach.RepObjects, reach.RepComponents, reach.RepLogicalBytes, reach.RepChunkCount, reach.RepChunkBytes, len(cl.chunks))
	srv, signer := newTestServerAndSignerFor(t, l.s)
	ts := httptest.NewServer(srv)
	defer ts.Close()
	for _, x := range []struct{ o, n int }{{0, 42}, {8704, 4096}, {884224 - 7000, 286720}, {len(raw) - 176000, 151623}} {
		stop := x.o + x.n - 1
		b0 := l.s.rep.rangeReads.Load()
		r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/tar", nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", x.o, stop)})
		data, err := io.ReadAll(r.Body)
		r.Body.Close()
		cr := fmt.Sprintf("bytes %d-%d/%d", x.o, stop, len(raw))
		if err != nil || r.StatusCode != http.StatusPartialContent || r.Header.Get("Content-Range") != cr || !bytes.Equal(data, raw[x.o:stop+1]) || l.s.rep.rangeReads.Load() != b0+1 {
			t.Fatalf("not an exact native signed range: %d+%d code=%d len=%d err=%v route=%d", x.o, x.n, r.StatusCode, len(data), err, l.s.rep.rangeReads.Load()-b0)
		}
		t.Logf("MA32EXACT signed %d+%d %x", x.o, x.n, sha256.Sum256(data))
	}
	if r, err := l.s.repOpenReader(man, byteRange{start: 5, end: 10}); r == nil || err != nil {
		t.Fatalf("canonical digest fixture: %v", err)
	} else {
		r.close()
	}
}
func BenchmarkMA32Probe(b *testing.B) {
	l := newRepLab(b, repModeOff)
	p := ma32RawUnsupported()
	r := &ma32Reads{ReaderAt: bytes.NewReader(p)}
	m := ma32Man(p)
	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := l.s.repConstructMem(m, r, nil, 0, false, nil); !errors.Is(err, errRepUnsupported) {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(r.calls)/float64(b.N), "reads/op")
}
func BenchmarkMA32Dormant(b *testing.B) {
	l := newRepLab(b, repModeOff)
	keys := make([]string, 32768)
	for i := range keys {
		keys[i] = fmt.Sprintf("file-%06d", i)
	}
	m := ma32Man(ma32RawUnsupported())
	b.ReportAllocs()
	for b.Loop() {
		c := l.s.newRepReachCtx(&reachabilityResult{})
		for _, k := range keys {
			if c.closureOf(k, m) != nil {
				b.Fatal("unexpected root")
			}
		}
	}
}
func BenchmarkMA32Reach(b *testing.B) {
	l := newRepLab(b, repModePrefer)
	l.put("tar", ma32Tar(b))
	l.put("snap", repTestMerkleSnapshot(1, repTestKeys(4800, 110), nil))
	l.put("other", repTestMerkleSnapshot(1, repTestKeys(4500, 124), nil))
	b.ReportAllocs()
	for b.Loop() {
		r, e := l.s.computeReachability(false)
		if e != nil || r.RepRoots != 3 || !r.OK() {
			b.Fatalf("invalid closure: %+v %v", r.Issues, e)
		}
	}
}
func BenchmarkMA32NativeRanges(b *testing.B) {
	l := newRepLab(b, repModePrefer)
	raw := ma32Tar(b)
	l.put("tar", raw)
	_, m := l.manifest("tar")
	for _, c := range []struct {
		name string
		o, n int
	}{{"4K", 8704, 4096}, {"64K", 14336, 65536}, {"CrossMembers", 884224 - 7000, 286720}} {
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(c.n))
			want := raw[c.o : c.o+c.n]
			sink := ma32Check{want: want}
			for b.Loop() {
				rd, err := l.s.repOpenReader(m, byteRange{int64(c.o), int64(c.o + c.n - 1)})
				if err != nil || rd == nil {
					b.Fatal(err)
				}
				sink.at = 0
				for {
					p, e := rd.next()
					if e == io.EOF {
						break
					}
					if e != nil {
						b.Fatal(e)
					}
					if _, e = sink.Write(p); e != nil {
						b.Fatal(e)
					}
				}
				rd.close()
				if sink.at != len(want) {
					b.Fatal("short native range")
				}
			}
		})
	}
}

type ma32Check struct {
	want []byte
	at   int
}

func (c *ma32Check) Write(p []byte) (int, error) {
	if len(p) > len(c.want)-c.at || !bytes.Equal(p, c.want[c.at:c.at+len(p)]) {
		return 0, errRepMismatch
	}
	c.at += len(p)
	return len(p), nil
}
func BenchmarkMA32Gate(b *testing.B) {
	var g fgGate
	b.ReportAllocs()
	for b.Loop() {
		g.enter()
		g.exit()
	}
}
func BenchmarkMA32FIFOMemo(b *testing.B) {
	q := repQueue{done: map[string]string{}}
	keys := make([]string, repDeferDoneMax*4)
	for i := range keys {
		keys[i] = fmt.Sprintf("%064x", i)
	}
	for _, k := range keys[:repDeferDoneMax] {
		q.remember(k, "memo")
	}
	i := repDeferDoneMax
	b.ReportAllocs()
	for b.Loop() {
		q.remember(keys[i], "memo")
		i = (i + 1) % len(keys)
	}
}
