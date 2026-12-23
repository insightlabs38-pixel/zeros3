package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type managed114Obj struct {
	key  string
	data []byte
	sha  [32]byte
	sm   *servedManifest
	kind repKind
}

func managed114Read(t *testing.T, s *Store, o managed114Obj, off, n int64, span bool) []byte {
	t.Helper()
	var r objectReader
	if span {
		r = s.openServedReaderFor(o.sm, byteRange{off, off + n - 1}, false)
	} else {
		r = s.openBodyReaderFor(o.sm, byteRange{off, off + n - 1}, false)
	}
	defer r.close()
	var b []byte
	for {
		p, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		b = append(b, p...)
	}
	if int64(len(b)) != n || !bytes.Equal(b, o.data[off:off+n]) {
		t.Fatal("native exact managed read", o.key, off, n)
	}
	return b
}
func TestBacklogManaged114(t *testing.T) {
	root := os.Getenv("ZEROS3_MANAGED114_ROOT")
	names := []string{"loop-20300.dex", "loop-20301.dex", "loop-20302.dex", "calendar-23.dex", "calendar-24.dex", "calendar-25.dex", "kiss-228.dex", "kiss-229.dex"}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	s.writeBinaryManifests = true
	var objs []managed114Obj
	for _, n := range names {
		p, e := os.ReadFile(filepath.Join(root, n))
		if e != nil {
			t.Fatal(e)
		}
		o := managed114Obj{key: n, data: p, sha: sha256.Sum256(p)}
		objs = append(objs, o)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(p), true, ingestOptions{size: int64(len(p)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", n, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	if e = s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	opt := OptimizePolicy{AuthPolicy: AuthPolicy{Apply: true, Order: "oldest", AllowDelta: true, AllowRep: true, CodecReplay: true, MaxDepth: 3, HardCodecs: true}, Profile: "archive", Canonical: true, Splice: true, Executables: true, SparseFiles: true, FastReencode: true}
	rep, e := s.AuthorityOptimize(t.Context(), opt)
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("actual native planner applied=%d options=%d", rep.Applied, rep.Options)
	if _, e = s.placeAuthorityArchive(t.Context(), 0, false, 0, 0, 0); e != nil {
		t.Fatal(e)
	}
	dir := s.root
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	heat93Verify(t, s)
	var adopted []managed114Obj
	for i, o := range objs {
		rec, e := s.authLoad(o.sha)
		if e != nil {
			t.Fatal(e)
		}
		if rec == nil {
			t.Logf("object=%s no native authority record", o.key)
			continue
		}
		kind := repKind(0)
		if rec.Form == authFormRep && rec.Root != nil {
			kind, _, e = s.repTopCodec(rec.Root)
			if e != nil {
				t.Fatal(e)
			}
		}
		t.Logf("object=%s form=%d kind=%d bytes=%d", o.key, rec.Form, kind, len(o.data))
		if rec.Form != authFormRep || kind != repKindDEX {
			continue
		}
		obj, e := s.lookupObject("b", o.key)
		if e != nil {
			t.Fatal(e)
		}
		objs[i].sm, e = s.servedManifest(obj.manifestUUID, obj.manifestSHA256)
		if e != nil {
			t.Fatal(e)
		}
		objs[i].kind = kind
		adopted = append(adopted, objs[i])
	}
	if len(adopted) == 0 {
		t.Log("native optimizer did not adopt managed DEX under this policy; no managed-read cache performance claimed")
		return
	}
	if len(adopted) > 2 {
		adopted = adopted[:2]
	}
	for _, budget := range []int64{0, 2 << 20, 32 << 20} {
		for _, shape := range []string{"same-window", "adjacent", "alternating"} {
			if len(adopted) < 2 && shape == "alternating" {
				continue
			}
			s.SetWindowCache(0)
			s.SetWindowCache(budget)
			at, cpu := time.Now(), heat93CPU()
			for j := 0; j < 12; j++ {
				i := 0
				if shape == "alternating" {
					i = j % len(adopted)
				}
				o := adopted[i]
				off := int64(4096 * 4)
				if shape == "adjacent" {
					off += int64(j * 4096)
				}
				if shape == "alternating" {
					off += int64((j / 2) * 4096)
				}
				start := time.Now()
				_ = managed114Read(t, s, o, off, 4096, true)
				t.Logf("native budget=%d shape=%s request=%d key=%s wall=%s", budget, shape, j, o.key, time.Since(start))
			}
			st := s.WindowCacheStats()
			t.Logf("budget=%d shape=%s CPU=%s wall=%s hits=%d misses=%d spanHits=%d spanMisses=%d kept=%d bytes=%d", budget, shape, heat93CPU()-cpu, time.Since(at), st.Hits, st.Misses, st.SpanHits, st.SpanMisses, st.SpanKept, st.Bytes)
		}
	}
	// Explicit short-lived test cohort retaining the verified whole output for
	// each exact manifest, with a hard experimental 16 MiB aggregate bound.
	s.SetWindowCache(0)
	at, cpu := time.Now(), heat93CPU()
	cache := map[[32]byte][]byte{}
	used := 0
	for j := 0; j < 12; j++ {
		o := adopted[j%len(adopted)]
		off := int64(4096 * (4 + j/2))
		p, ok := cache[o.sha]
		if !ok {
			if used+len(o.data) > 16<<20 {
				t.Fatal("fixture exceeds cohort budget")
			}
			p = managed114Read(t, s, o, 0, int64(len(o.data)), false)
			if sha256.Sum256(p) != o.sha {
				t.Fatal("whole proof")
			}
			cache[o.sha] = p
			used += len(p)
		}
		if !bytes.Equal(p[off:off+4096], o.data[off:off+4096]) {
			t.Fatal("reused exact range")
		}
	}
	t.Logf("verified-cohort shape=alternating roots=%d retained=%d CPU=%s wall=%s", len(cache), used, heat93CPU()-cpu, time.Since(at))
	heat93Verify(t, s)
}
