package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestBacklogNativePriceCompressor1921(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := os.Getenv("ZS_DOT_GENERIC1902")
	if dir == "" {
		dir = "/tmp/zs-resume/studies/1902/data"
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("versions"))
	ok(s.KeepVersions("versions"))
	m := &authMigrator{ctx: t.Context(), s: s, pol: (AuthPolicy{MinSaving: .001, MinObject: 4096, MaxDepth: 2, MaxBases: 2, AllowDelta: true, Workers: 2}).norm(), refs: map[[32]byte]int{}, phys: map[[32]byte]int64{}, depth: map[int]int{}, idx: &authIdxCache{budget: authIdxCacheBytes, m: map[[32]byte]*authIdxEnt{}}}
	var data [][]byte
	for i := 0; i < 6; i++ {
		for _, v := range []string{"8.19.0", "8.23.0", "8.24.0"} {
			b, e := os.ReadFile(filepath.Join(dir, fmt.Sprintf("%d-%s.bin", i, v)))
			ok(e)
			o, e := s.PutObject("versions", fmt.Sprint(i), b, "application/octet-stream", nil)
			ok(e)
			man, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
			ok(e)
			sha, e := decodeHexSHA256(man.ObjectSHA256)
			ok(e)
			m.order = append(m.order, &authObj{sha: sha, man: man, bucket: "versions", key: fmt.Sprint(i)})
			m.countChunks(man.Chunks)
			data = append(data, b)
		}
	}
	type row struct {
		o *authObj
		c *authCand
	}
	var rows []row
	for i := 0; i < 6; i++ {
		j := 3 * i
		target := data[j+2]
		o := m.order[j+2]
		sources := []xdSrc{{m.order[j].sha, data[j]}, {m.order[j+1].sha, data[j+1]}}
		sk := authFeatures(target, 16)
		stock := m.stockBestDelta1921(o, target, sk, sources, []int{j, j + 1})
		cand := m.bestDelta(o, target, sk, sources, []int{j, j + 1})
		if !reflect.DeepEqual(stock, cand) {
			t.Fatal("whole native selected delta", i)
		}
		if cand == nil {
			t.Logf("member=%d no admissible native delta", i)
			continue
		}
		rows = append(rows, row{o, cand})
		t.Logf("member=%d target=%x blob=%x pieces=%d bytes=%d added=%d", i, o.sha, sha256.Sum256(cand.blob), len(cand.rec.Pieces), len(cand.blob), cand.added)
	}
	if len(rows) < 4 {
		t.Fatal("insufficient native candidates", len(rows))
	}
	for _, current := range []bool{false, true} {
		m.pol.PriceCurrentStorage = current
		shared := m.deltaPriceCompressor()
		for _, r := range rows {
			fresh := newCompressor(!current)
			a, e := m.deltaAddedBytes(r.o, r.c.rec, r.c.blob, r.c.pins, fresh)
			ok(e)
			b, e := m.deltaAddedBytes(r.o, r.c.rec, r.c.blob, r.c.pins, shared)
			ok(e)
			if a != b {
				t.Fatal("candidate pricing identity", a, b)
			}
			off := 0
			for _, p := range r.c.rec.Pieces {
				raw := r.c.blob[off : off+int(p.Len)]
				off += len(raw)
				old, oc := fresh.encode(raw)
				old = bytes.Clone(old)
				new, nc := shared.encode(raw)
				if nc != oc || !bytes.Equal(old, new) {
					t.Fatal("exact compressor payload/codec")
				}
			}
		}

		if current {
			if m.deltaPriceCompressor() != nil {
				t.Fatal("current price compressor should stay nil")
			}
		} else {
			if m.deltaPriceCompressor() == nil || m.deltaPriceCompressor() != m.deltaPriceComp {
				t.Fatal("private serial reuse")
			}
		}
	}
	for i, o := range m.order {
		b, e := s.manifestBytes(o.man)
		ok(e)
		if !bytes.Equal(b, data[i]) {
			t.Fatal("full native body")
		}
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
