package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func census949(s *Store) (map[string]liveMan, error) {
	out := map[string]liveMan{}
	e := s.eachLiveManifest(nil, func(lm liveMan) error {
		id := lm.man.ManifestUUID
		if prior, ok := out[id]; ok && prior.hash != lm.hash {
			return fmt.Errorf("manifest identity")
		}
		out[id] = lm
		return nil
	})
	return out, e
}
func delta949(p *projection945, prior, next map[string]liveMan) (add, drop int, e error) {
	apply := func(lm liveMan, sign int32) error {
		if lm.man.TotalLength < 1 {
			return nil
		}
		id, e := decodeHexSHA256(lm.man.ObjectSHA256)
		if e != nil {
			return e
		}
		u := count945{}
		if e = add945(u, lm.man); e != nil {
			return e
		}
		m := p.byBody[id]
		if m == nil {
			m = count945{}
			p.byBody[id] = m
		}
		for k, n := range u {
			m[k] += sign * n
			p.total[k] += sign * n
			p.edges += int(sign * n)
			if m[k] < 0 || p.total[k] < 0 {
				return fmt.Errorf("negative view count")
			}
			if m[k] == 0 {
				delete(m, k)
			}
			if p.total[k] == 0 {
				delete(p.total, k)
			}
		}
		if len(m) == 0 {
			delete(p.byBody, id)
		}
		p.roots += int(sign)
		return nil
	}
	for uuid, x := range prior {
		if now, ok := next[uuid]; !ok {
			if e = apply(x, -1); e != nil {
				return
			}
			drop++
		} else if x.hash != now.hash {
			e = fmt.Errorf("manifest changed at same identity")
			return
		}
	}
	for uuid, x := range next {
		if _, ok := prior[uuid]; !ok {
			if e = apply(x, 1); e != nil {
				return
			}
			add++
		}
	}
	return
}
func TestBacklogOutside949(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_949_ROOT")
	raw, e := os.ReadFile(filepath.Join(w, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	s.setRepMode(repModeOff)
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const keys = 512
	key := func(i int) string { return fmt.Sprintf("family/%02d/object/%04d", i/64, i) }
	body := func(i, ep int) []byte {
		id := (i + 13*ep) % 128
		off := id * 16381
		out := make([]byte, 0, 160<<10)
		start := (id % 4) * 131071
		out = append(out, raw[start:start+(128<<10)]...)
		return append(out, raw[off:off+(32<<10)]...)
	}
	put := func(i, ep int) {
		b := body(i, ep)
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", key(i), ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
	}
	snap := func() string {
		entries, e := s.captureSnapshotEntries("b", "")
		if e != nil {
			t.Fatal(e)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}
		if e = s.publishSnapshot(d); e != nil {
			t.Fatal(e)
		}
		return d.SnapshotID
	}
	p := projection945{total: count945{}, byBody: map[[32]byte]count945{}}
	prior := map[string]liveMan{}
	var snapA, snapB string
	for epoch := 0; epoch < 8; epoch++ {
		switch epoch {
		case 0:
			for i := range keys {
				put(i, 0)
			}
		case 1:
			snapA = snap()
		case 2:
			for i := 0; i < keys; i += 8 {
				put(i, 1)
			}
		case 3:
			snapB = snap()
		case 4:
			for i := 0; i < keys; i += 16 {
				if e = s.DeleteObject("b", key(i)); e != nil {
					t.Fatal(e)
				}
			}
			keep := 0
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
		case 5:
			if e = s.deleteSnapshot(snapA); e != nil {
				t.Fatal(e)
			}
		case 6:
			if e = s.deleteSnapshot(snapB); e != nil {
				t.Fatal(e)
			}
		case 7:
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
		}
		if e = s.nsConsolidate(true); e != nil {
			t.Fatal(e)
		}
		start := time.Now()
		next, e := census949(s)
		if e != nil {
			t.Fatal(e)
		}
		scan := time.Since(start)
		runtime.GC()
		var ma, mb runtime.MemStats
		runtime.ReadMemStats(&ma)
		start = time.Now()
		ad, dr, e := delta949(&p, prior, next)
		dt := time.Since(start)
		runtime.ReadMemStats(&mb)
		deltaA := mb.TotalAlloc - ma.TotalAlloc
		if e != nil {
			t.Fatal(e)
		}
		runtime.GC()
		runtime.ReadMemStats(&ma)
		start = time.Now()
		full, e := project945(s)
		ft := time.Since(start)
		runtime.ReadMemStats(&mb)
		fullA := mb.TotalAlloc - ma.TotalAlloc
		if e != nil || !reflect.DeepEqual(p, full) {
			t.Fatal("incremental projection differs from verified full enumeration", epoch, e)
		}
		if (epoch == 1 || epoch == 3 || epoch == 7) && (ad != 0 || dr != 0) {
			t.Fatal("duplicate snapshot/reopen changed distinct roots", epoch, ad, dr)
		}
		for _, f := range []int{0, 3, 7} {
			pol := OptimizePolicy{AuthPolicy: AuthPolicy{Bucket: "b", Prefix: fmt.Sprintf("family/%02d/", f), PriceCurrentStorage: true}, lean: true, noPlanCache: true}
			g, e := s.rgBuild(t.Context(), pol.norm())
			if e != nil {
				t.Fatal(e)
			}
			sub := p.scoped(g)
			for k, n := range p.total {
				if n-sub[k] != nativeCount945(g, k) {
					t.Fatal("outside count", epoch, f, k)
				}
			}
			for k, n := range g.extOnly {
				if p.total[k]-sub[k] != n {
					t.Fatal("outside only extra", epoch, f, k)
				}
			}
			for k, id := range g.cid {
				if p.total[k]-sub[k] != g.ext[id] {
					t.Fatal("interest count", epoch, f, k)
				}
			}
			g.close()
		}
		vr, e := s.Verify(true)
		if e != nil || !vr.OK() {
			t.Fatal("epoch deep", epoch, e, vr.Issues)
		}
		for i := 0; i < keys; i += 31 {
			if epoch >= 4 && i%16 == 0 {
				continue
			}
			version := 0
			if epoch >= 2 && i%8 == 0 {
				version = 1
			}
			ent, m, e := s.headServed("b", key(i))
			if e != nil {
				t.Fatal(e)
			}
			got, e := s.readServedRange(m, 0, ent.size)
			if e != nil || sha256.Sum256(got) != sha256.Sum256(body(i, version)) {
				t.Fatal("source body", epoch, i, e)
			}
		}
		t.Logf("delta949 epoch=%d manifests=%d added=%d dropped=%d distinct_bodies=%d chunks=%d edges=%d scan=%s delta=%s deltaalloc=%d full=%s fullalloc=%d", epoch, len(next), ad, dr, len(p.byBody), len(p.total), p.edges, scan, dt, deltaA, ft, fullA)
		prior = next
	}
}
