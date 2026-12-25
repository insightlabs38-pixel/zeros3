package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogAuthorityCensusForms1506(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF191_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	proof := s.newAuthProofSet()
	defer proof.close()
	hints := map[string]bool{}
	var originals [][]byte
	var names []string
	add := func(key string, b []byte) {
		if _, e := s.PutObject("b", key, b, "", nil); e != nil {
			t.Fatal(e)
		}
		names = append(names, key)
		originals = append(originals, b)
	}
	stage := func(b []byte, width int) []authPiece {
		sink := s.newComponentSink()
		defer sink.Abort()
		var pcs []authPiece
		for at := 0; at < len(b); at += width {
			p := b[at:min(at+width, len(b))]
			h := sha256.Sum256(p)
			if e := sink.add(h, p); e != nil {
				t.Fatal(e)
			}
			pcs = append(pcs, authPiece{SHA: h, Len: int64(len(p))})
			if len(pcs)%57 == 0 {
				hints[fmt.Sprintf("%x", h)] = true
			}
		}
		if e = sink.Flush(); e != nil {
			t.Fatal(e)
		}
		return pcs
	}
	pub := func(r *authRecord) {
		if _, _, e := proof.prove(context.Background(), r, nil, 0, nil); e != nil {
			t.Fatal(e)
		}
		if e := s.authPublish(r); e != nil {
			t.Fatal(e)
		}
	}
	for i := 0; i < 64; i++ {
		off := i * 97771 % (len(raw) - (512 << 10))
		p := append([]byte(nil), raw[off:off+(512<<10)]...)
		add(fmt.Sprintf("pin%03d", i), p)
		pub(&authRecord{SHA: sha256.Sum256(p), Size: int64(len(p)), Gen: 1, Form: authFormPin, Pieces: stage(p, 4096)})
	}
	for i := 0; i < 8; i++ {
		base := originals[i]
		p := append([]byte(nil), base...)
		off := (i*91371 + 9277) % (len(raw) - (128 << 10))
		copy(p[256<<10:], raw[off:off+(128<<10)])
		blob, refs, e := xdEncode([]xdSrc{{sha: sha256.Sum256(base), data: base}}, p, 64<<10)
		if e != nil || len(refs) != 1 {
			t.Fatal("delta", e)
		}
		add(fmt.Sprintf("delta%03d", i), p)
		pub(&authRecord{SHA: sha256.Sum256(p), Size: int64(len(p)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: refs, Pieces: stage(blob, 1024)})
	}
	for i := 0; i < 8; i++ {
		off := (i*47193 + 37373) % (len(raw) - (768 << 10))
		p := append([]byte(nil), raw[off:off+(768<<10)]...)
		key := fmt.Sprintf("rep%03d", i)
		add(key, p)
		ent, _, e := s.HeadObject("b", key)
		if e != nil {
			t.Fatal(e)
		}
		b := s.newRepBuilder(32<<20, nil, nil)
		r := &repObject{Kind: repKindConcat, Size: int64(len(p))}
		for j := 0; j < 2; j++ {
			part := p[j*(384<<10) : (j+1)*(384<<10)]
			id, e := b.putBlob(part)
			if e != nil {
				t.Fatal(e)
			}
			r.Members = append(r.Members, repMember{Role: repStored, SHA: id, Size: int64(len(part))})
		}
		data, e := r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		id, e := b.putBlob(data)
		if e != nil {
			t.Fatal(e)
		}
		if e = b.flush(); e != nil {
			t.Fatal(e)
		}
		root := &repRoot{ManifestUUID: ent.manifestUUID, ObjSHA: sha256.Sum256(p), ObjSize: int64(len(p)), Rep: id, Descs: b.descs}
		cl, e := s.repClosureOf(root)
		if e != nil {
			t.Fatal("native rep closure", e)
		}
		for j, cr := range cl.chunks {
			if j%3 == 0 {
				hints[cr.SHA256] = true
			}
		}
		pub(&authRecord{SHA: sha256.Sum256(p), Size: int64(len(p)), Gen: 1, Form: authFormRep, Root: root})
		b.close()
	}
	for _, hint := range []bool{false, true} {
		var dm map[string]bool
		if hint {
			dm = hints
		}
		want, e := s.stockDiscover1498(t.Context(), "b", dm, 1<<20)
		if e != nil {
			t.Fatal(e)
		}
		if want.roots != 80 || want.records != 80 || want.edges != 8 || want.components < 8192 {
			t.Fatal("geometry", want.roots, want.records, want.edges, want.components)
		}
		for rep := 0; rep < 6; rep++ {
			for _, cand := range []bool{rep%2 == 1, rep%2 == 0} {
				runtime.GC()
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				at := time.Now()
				var r authorityRepairDiscovery
				if cand {
					r, e = s.discoverAuthorityRepair(t.Context(), "b", dm, 1<<20)
				} else {
					r, e = s.stockDiscover1498(t.Context(), "b", dm, 1<<20)
				}
				elapsed := time.Since(at)
				runtime.ReadMemStats(&m1)
				if e != nil || !reflect.DeepEqual(r, want) {
					t.Fatal("exact full diagnostic", e)
				}
				t.Logf("authoritycensus1506 hint=%t candidate=%t rep=%d roots=%d records=%d edges=%d components=%d candidates=%d ms=%.3f alloc=%d", hint, cand, rep, r.roots, r.records, r.edges, r.components, len(r.candidates), float64(elapsed.Microseconds())/1e3, m1.TotalAlloc-m0.TotalAlloc)
			}
		}
	}
	for i, key := range names {
		_, b, e := s.GetObject("b", key)
		if e != nil || !bytes.Equal(b, originals[i]) {
			t.Fatal("exact native whole", key, e)
		}
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
}
