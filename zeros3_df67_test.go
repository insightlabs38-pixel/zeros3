package main

import (
	"os"
	"path/filepath"
	"testing"
)

// df67SealStore returns a store whose active segment (format 2, or format 1
// when v1) holds n small objects, its directory and the acknowledged bodies.
func df67SealStore(t *testing.T, v1 bool, n, size int) (*Store, string, map[string][]byte) {
	t.Helper()
	useProductionLayout(t)
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	if v1 {
		mustOK(t, s.Close())
		df61DropFeature(t, dir, segHeaderV2Feature)
		s, err = OpenStore(dir)
		mustOK(t, err)
	}
	t.Cleanup(func() { s.Close() })
	return s, dir, p1cPutN(t, s, "a", n, size)
}

// df67SealedPacks proves every pack of dir is named by the SHA-256 of its body
// (the full streaming verification) and returns how many there are.
func df67SealedPacks(t *testing.T, dir string) int {
	t.Helper()
	packs := packFiles(t, dir)
	for _, p := range packs {
		info, _, err := verifyPackFile(p)
		mustOK(t, err)
		if filepath.Base(p) != info.id+packFileSuffix {
			t.Fatalf("pack %s is named by a digest that is not its body's (%s)", filepath.Base(p), info.id)
		}
	}
	return len(packs)
}

// TestDF67SealProvesDurableBody: a seal takes the pack's body digest from the
// durable segment bytes and proves them first, so a damaged payload, record
// header, header or tiling is refused before any index or footer is written,
// the segment stays (readable, sealed later), and the eventual pack is named by
// the digest of its own bytes. Formats 1 and 2.
func TestDF67SealProvesDurableBody(t *testing.T) {
	for _, v1 := range []bool{false, true} {
		name := "format2"
		if v1 {
			name = "format1"
		}
		t.Run(name, func(t *testing.T) {
			for _, dmg := range []string{"payload", "record-header", "segment-header", "last-payload"} {
				t.Run(dmg, func(t *testing.T) {
					s, dir, acked := df67SealStore(t, v1, 40, 3000)
					segs := segFiles(t, dir)
					if len(segs) != 1 {
						t.Fatalf("segments = %v", segs)
					}
					s.segs.mu.Lock()
					seg := s.segs.active
					s.segs.mu.Unlock()
					if seg == nil || seg.v2 == v1 || len(seg.entries) < 80 {
						t.Fatalf("active segment %+v", seg)
					}
					e := seg.entries[len(seg.entries)/2]
					var off int64
					switch dmg {
					case "payload":
						off = int64(e.off) + int64(e.stored)/2
					case "record-header":
						off = int64(e.off) - e.recHdr() + 9 // inside the digest (v1) or the anchor (v2)
					case "segment-header":
						off = 3
					case "last-payload":
						last := seg.entries[len(seg.entries)-1]
						off = int64(last.off) + int64(last.stored) - 1
					}
					f, err := os.OpenFile(segs[0], os.O_RDWR, 0)
					mustOK(t, err)
					defer f.Close()
					var b [1]byte
					_, err = f.ReadAt(b[:], off)
					mustOK(t, err)
					_, err = f.WriteAt([]byte{b[0] ^ 0x40}, off)
					mustOK(t, err)
					size0, err := os.Stat(segs[0])
					mustOK(t, err)

					fails := s.segs.nSealFails.Load()
					s.sealSegments()
					if s.segs.nSealFails.Load() != fails+1 {
						t.Fatalf("a seal over damaged %s bytes did not fail", dmg)
					}
					if n := len(packFiles(t, dir)); n != 0 {
						t.Fatalf("%d packs after a refused seal", n)
					}
					if st, err := os.Stat(segs[0]); err != nil || st.Size() != size0.Size() {
						t.Fatalf("refused seal changed the segment: %v (size %d -> %d)", err, size0.Size(), st.Size())
					}

					// Repair the byte: the retired segment seals at the next pause into
					// a pack named by its own body, and every object reads exactly.
					_, err = f.WriteAt(b[:], off)
					mustOK(t, err)
					s.sealSegments()
					if n := df67SealedPacks(t, dir); n != 1 || len(segFiles(t, dir)) != 0 {
						t.Fatalf("after repair: packs=%d segments=%v", n, segFiles(t, dir))
					}
					p1cCheck(t, s, acked)
					p1cVerify(t, s)
				})
			}
		})
	}
}

// TestDF67AdoptedSegmentSeals: a segment re-adopted at open (no digest state
// carried over) keeps taking records and seals into a pack named by the digest
// of its own bytes, after a clean close, a cut torn tail and a refused
// truncated tail. The same holds for a segment sealed during recovery.
func TestDF67AdoptedSegmentSeals(t *testing.T) {
	for _, v1 := range []bool{false, true} {
		// 30 KB bodies: the segment spans several proof runs
		s, dir, acked := df67SealStore(t, v1, 30, 30000)
		mustOK(t, s.Close())
		segs := segFiles(t, dir)
		if len(segs) != 1 {
			t.Fatalf("segments = %v", segs)
		}
		// a torn tail: half of a record header after the last record
		f, err := os.OpenFile(segs[0], os.O_RDWR|os.O_APPEND, 0)
		mustOK(t, err)
		_, err = f.Write(make([]byte, 7))
		mustOK(t, err)
		mustOK(t, f.Close())
		s = p1cReopen(t, dir)
		if s.segs.active == nil || s.segs.active.path != segs[0] {
			t.Fatalf("segment not re-adopted: %+v", s.segs.active)
		}
		for k, v := range p1cPutN(t, s, "b", 30, 20000) {
			acked[k] = v
		}
		s.sealSegments()
		if n := df67SealedPacks(t, dir); n != 1 || len(segFiles(t, dir)) != 0 {
			t.Fatalf("v1=%v: packs=%d segments=%v", v1, n, segFiles(t, dir))
		}
		p1cCheck(t, s, acked)
		p1cVerify(t, s)
		mustOK(t, s.Close())

		// recovery seals every segment but the newest small one
		s = p1cReopen(t, dir)
		for k, v := range p1cPutN(t, s, "c", 10, 2500) {
			acked[k] = v
		}
		mustOK(t, s.Close())
		old := filepath.Join(dir, segDirName, "0000000000000001"+filepath.Ext(segFiles(t, dir)[0]))
		cur := segFiles(t, dir)[0]
		if old == cur {
			old = filepath.Join(filepath.Dir(cur), "00000000000000ff"+filepath.Ext(cur))
		}
		data, err := os.ReadFile(cur)
		mustOK(t, err)
		mustOK(t, os.WriteFile(old, data, 0o644)) // an older copy recovery must seal (same records)
		s = p1cReopen(t, dir)
		if n := df67SealedPacks(t, dir); n < 2 {
			t.Fatalf("v1=%v: recovery sealed %d packs", v1, n)
		}
		p1cCheck(t, s, acked)
		p1cVerify(t, s)
	}
}
