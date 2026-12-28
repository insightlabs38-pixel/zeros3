package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativePackWindowFD2692(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	defer s.Close()
	must(s.CreateBucket("fixture"))
	const n = 48
	const size = 128 << 10
	type item struct {
		k   string
		sum [32]byte
		v   []byte
	}
	var items []item
	for half := 0; half < 2; half++ {
		b, e := s.newPackBuilder(tierCold, nil, n/2)
		must(e)
		comp := newPackCompressor()
		comp.native, comp.blockLog = true, 16
		for i := half * n / 2; i < (half+1)*n/2; i++ {
			v := src[i*size : (i+1)*size]
			sum := sha256.Sum256(v)
			payload, ok := comp.encodeNative(v)
			if !ok {
				t.Fatal("actual native restartable record", i)
			}
			b.addEncoded(sum, len(v), payload, packCodecNative)
			items = append(items, item{fmt.Sprintf("src/%02d", i), sum, v})
		}
		path, entries, e := b.Finish()
		must(e)
		_, _, e = verifyPackFile(path)
		must(e)
		_, e = s.publishPack(tierCold, path, entries)
		must(e)
	}
	for _, it := range items {
		md := md5.Sum(it.v)
		m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(it.sum[:]), Length: int64(len(it.v))}}, int64(len(it.v)), it.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
		_, _, e := s.publish(publicationIntent{bucket: "fixture", key: it.k, man: m})
		must(e)
	}
	st := s.packSnap()
	run := func(use bool) (int64, int64, int64) {
		var reads, wire, hit int64
		for iter := 0; iter < 4; iter++ {
			for i, it := range items {
				loc, ok := st.lookup(it.sum)
				if !ok || loc.codec != packCodecNative {
					t.Fatal("actual native packed location", i)
				}
				w := &packWindows{}
				if use {
					w.fds = &s.fds
				}
				for _, off := range []int64{int64((i % 8) * 4096), 65536 + int64((i%8)*4096)} {
					v, at, e := st.readPackedSpan(it.sum, loc, off, 4096, nil, w, &s.fds)
					must(e)
					if off < at || off+4096 > at+int64(len(v)) || !bytes.Equal(v[off-at:off-at+4096], it.v[off:off+4096]) {
						t.Fatal("exact native selected block", i, off, at)
					}
				}
				reads += w.Reads
				wire += w.Bytes
				hit += w.Hits
			}
		}
		return reads, wire, hit
	}
	var wantRead, wantBytes, wantHit int64
	for rep := 0; rep < 5; rep++ {
		for a0 := 0; a0 < 2; a0++ {
			arm := (a0 + rep) % 2
			s.fds.purge()
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			before := s.fds.opens.Load()
			at := time.Now()
			reads, wire, hit := run(arm == 1)
			wall := time.Since(at)
			runtime.ReadMemStats(&m1)
			opened := s.fds.opens.Load() - before
			if wantRead == 0 {
				wantRead, wantBytes, wantHit = reads, wire, hit
			}
			if reads != wantRead || wire != wantBytes || hit != wantHit || reads == 0 {
				t.Fatal("window geometry changed", reads, wire, hit)
			}
			if arm == 1 && opened > 2 {
				t.Fatal("two actual pack descriptor opens expected", opened)
			}
			t.Logf("actual native windows arm=%d rep=%d reads=%d bytes=%d hits=%d fd-cache opens=%d wall=%s alloc=%d", arm, rep, reads, wire, hit, opened, wall, m1.TotalAlloc-m0.TotalAlloc)
		}
	}
	w := &packWindows{fds: &s.fds}
	parallelFor(len(items), 4, 1, func(i int) {
		it := items[i]
		loc, ok := st.lookup(it.sum)
		if !ok {
			t.Error("parallel missing locator", i)
			return
		}
		off := int64(32768)
		out, at, e := st.readPackedSpan(it.sum, loc, off, 4096, nil, w, &s.fds)
		if e != nil || off < at || off+4096 > at+int64(len(out)) || !bytes.Equal(out[off-at:off-at+4096], it.v[off:off+4096]) {
			t.Error("parallel exact native span", i, e)
		}
	})
	for _, it := range items {
		_, v, e := s.GetObject("fixture", it.k)
		must(e)
		if !bytes.Equal(v, it.v) {
			t.Fatal("actual current", it.k)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
