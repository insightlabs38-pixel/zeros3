package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

func TestBacklogZipSeekLifetime1609(t *testing.T) {
	defer func() { zipTableObserve1609 = nil }()
	for _, fixture := range []struct{ name, path string }{{"deflate-heavy", filepath.Join(os.Getenv("ZEROS3_1591_FIXTURES"), "deflate-heavy.zip")}, {"opaque-mixed", filepath.Join(os.Getenv("ZEROS3_1563_FIXTURES"), "method-12-191.zip")}} {
		raw, e := os.ReadFile(fixture.path)
		if e != nil {
			t.Fatal(e)
		}
		dir := t.TempDir()
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if _, e = s.PutObject("b", "original", raw, "application/zip", nil); e != nil {
			t.Fatal(e)
		}
		_, m, e := s.HeadObject("b", "original")
		if e != nil {
			t.Fatal(e)
		}
		canon := &repCanon{}
		root, _, e := s.repConstructOpt(m, nil, nil, 0, true, nil, canon, false)
		if e != nil || canon.File == nil {
			t.Fatal("actual native ZIP", fixture.name, e)
		}
		done := s.beginOp()
		ing, e := s.ingestStream(io.NewSectionReader(canon.File, 0, canon.Size), true, ingestOptions{size: canon.Size, overlapFlush: true})
		if e == nil && (ing.size != canon.Size || ing.objSHA256 != canon.SHA) {
			e = fmt.Errorf("canonical identity")
		}
		if e == nil {
			_, e = s.commitIngested("b", "canonical", ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		if e != nil {
			t.Fatal(e)
		}
		_, cm, e := s.HeadObject("b", "canonical")
		if e != nil {
			t.Fatal(e)
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		rc := newRepReadCache(repReadCacheBytes)
		src := s.newRepSource(root.Descs, nil)
		body := s.newAuthObjAt(cm)
		env := &repEnv{Src: src, Limits: repProdLimits, Cache: rc, Body: func(id [32]byte, size int64) (io.ReaderAt, error) {
			if id != canon.SHA || size != canon.Size {
				return nil, fmt.Errorf("wrong body")
			}
			return body, nil
		}}
		var ptr uintptr
		var backing int
		zipTableObserve1609 = func(b []byte) { ptr = uintptr(unsafe.Pointer(unsafe.SliceData(b))); backing = cap(b) }
		c, e := env.open(root.Rep)
		if e != nil || c.Rep.Kind != repKindZip {
			t.Fatal("native root", e)
		}
		segs, e := zipParse(c)
		if e != nil {
			t.Fatal(e)
		}
		k := -1
		var z *dfSeek
		for i := range segs {
			if segs[i].kind != zipSegDeflate || len(segs[i].units) < 2 {
				continue
			}
			v, e := zipSeekOf(c, i, &segs[i])
			if e != nil {
				t.Fatal(e)
			}
			if v != nil {
				k, z = i, v
				break
			}
		}
		if k < 0 {
			t.Logf("zip1609 fixture=%s no native predictive seeker", fixture.name)
		} else {
			seg := &segs[k]
			units := len(seg.units)
			var aliases, bytesAliased, unitBytes int64
			hashes := make([][32]byte, units)
			for i := range seg.units {
				u, e := z.unit(c, i)
				if e != nil || !bytes.Equal(u, seg.units[i]) {
					t.Fatal("exact unit lookup", e)
				}
				hashes[i] = sha256.Sum256(u)
				unitBytes += int64(len(u))
				if len(u) > 0 {
					p := uintptr(unsafe.Pointer(unsafe.SliceData(u)))
					if p >= ptr && p-ptr < uintptr(backing) {
						aliases++
						bytesAliased += int64(len(u))
					}
				}
			}
			rc.mu.Lock()
			table, haveT := rc.derived[root.Rep]
			seek, haveZ := rc.derived[z.key]
			rc.mu.Unlock()
			if !haveT || !haveZ {
				t.Fatal("both real cache entries expected", haveT, haveZ)
			}
			origOff := seg.out + min(seg.outLen/2, max(0, seg.outLen-4096))
			segs = nil
			seg = nil
			for i := 0; i < 64; i++ {
				rc.mu.Lock()
				_, has := rc.derived[root.Rep]
				_, still := rc.derived[z.key]
				slack := rc.max - rc.cost
				rc.mu.Unlock()
				if !has {
					if !still {
						t.Fatal("seek evicted before proof")
					}
					break
				}
				if i == 63 {
					t.Fatal("did not evict table")
				}
				cost := min(rc.max/4, max(int64(1), slack+1))
				key := sha256.Sum256([]byte(fmt.Sprintf("owned cache pressure-%d", i)))
				rc.putDerived(key, struct{}{}, cost)
			}
			rc.mu.Lock()
			_, haveT = rc.derived[root.Rep]
			after, haveZ := rc.derived[z.key]
			rc.mu.Unlock()
			if haveT || !haveZ || after.cost != seek.cost {
				t.Fatal("exact cache ownership boundary", haveT, haveZ)
			}
			for i, want := range hashes {
				u, e := z.unit(c, i)
				if e != nil || sha256.Sum256(u) != want {
					t.Fatal("unit still exact after table eviction", e)
				}
			}
			t.Logf("zip1609 fixture=%s table_backing=%d old_table_charge=%d seeker_charge=%d units=%d unit_bytes=%d alias_units=%d alias_bytes=%d table_evicted=%v seeker_still_cached=%v", fixture.name, backing, table.cost, seek.cost, units, unitBytes, aliases, bytesAliased, !haveT, haveZ)
			var got bytes.Buffer
			n := min(int64(4096), int64(len(raw))-origOff)
			if e = zipReadRange(c, origOff, n, &got); e != nil || !bytes.Equal(got.Bytes(), raw[origOff:origOff+n]) {
				t.Fatal("exact native selected after eviction", e)
			}
		}
		zipTableObserve1609 = nil
		n, sum, e := env.reconstruct(root.Rep, io.Discard)
		if e != nil || n != int64(len(raw)) || sum != sha256.Sum256(raw) {
			t.Fatal("actual complete native original", e)
		}
		src.close()
		body.close()
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal("native deep", e, v.Issues)
		}
		s.Close()
		canon.close()
		os.RemoveAll(dir)
	}
}
