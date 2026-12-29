package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

type nativeTemporalLocator3871 struct {
	kind, log uint8
	sum       [32]byte
	off, clen uint32
}
type temporalLocatorVersion3871 struct {
	g   uint16
	loc nativeTemporalLocator3871
}

func encodeLocator3871(b []byte, x nativeTemporalLocator3871) []byte {
	b = append(b, x.kind)
	if x.kind == volData {
		b = append(b, x.log)
		b = append(b, x.sum[:]...)
		b = binary.LittleEndian.AppendUint32(b, x.off)
		b = binary.LittleEndian.AppendUint32(b, x.clen)
	}
	return b
}
func parseLocator3871(b []byte) (nativeTemporalLocator3871, int, error) {
	if len(b) == 0 {
		return nativeTemporalLocator3871{}, 0, fmt.Errorf("short locator")
	}
	x := nativeTemporalLocator3871{kind: b[0]}
	if x.kind == volHole || x.kind == volZero {
		return x, 1, nil
	}
	if x.kind != volData || len(b) < 42 {
		return x, 0, fmt.Errorf("locator shape")
	}
	x.log = b[1]
	copy(x.sum[:], b[2:34])
	x.off = binary.LittleEndian.Uint32(b[34:38])
	x.clen = binary.LittleEndian.Uint32(b[38:42])
	return x, 42, nil
}
func TestBacklogNativeTemporalVolumeLocator3871(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type cut struct {
		Cut   int
		Bytes int
		SHA   string
	}
	var old []cut
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3789/out/producer.json")
	must(e)
	must(json.Unmarshal(raw, &old))
	var newSource struct{ Cuts []cut }
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3870/out/producer.json")
	must(e)
	must(json.Unmarshal(raw, &newSource))
	const base = "/workspace/scratch/59970b1bf780"
	for _, suite := range []struct {
		name, dir string
		cuts      []cut
	}{{"prior17", base + "/zs-chain3789-a", old}, {"new13", base + "/zs-temporal3870-a", newSource.Cuts}} {
		for _, fan := range []int{32, 256} {
			t.Run(fmt.Sprintf("%s-%d", suite.name, fan), func(t *testing.T) {
				s, e := OpenStore(t.TempDir())
				must(e)
				defer s.Close()
				var roots []*VolumeRoot
				var originals [][]byte
				var prior []byte
				for _, c := range suite.cuts {
					b, e := os.ReadFile(filepath.Join(suite.dir, fmt.Sprintf("cut%02d.sqlite", c.Cut)))
					must(e)
					if len(b) != c.Bytes || len(b)%4096 != 0 || fmt.Sprintf("%x", sha256.Sum256(b)) != c.SHA {
						t.Fatal("actual source")
					}
					var w *VolumeWriter
					if len(roots) == 0 {
						w, e = s.volumeCreateWriter(int64(len(b)), VolumeGeometry{Block: 4096, Fanout: fan})
					} else {
						p := roots[len(roots)-1]
						w, e = s.VolumeOpenWriter(p.Volume, p.Gen)
					}
					must(e)
					must(w.Resize(int64(len(b))))
					for at := 0; at < len(b); at += 4096 {
						if at+4096 <= len(prior) && bytes.Equal(prior[at:at+4096], b[at:at+4096]) {
							continue
						}
						n, e := w.WriteAt(b[at:at+4096], int64(at))
						must(e)
						if n != 4096 {
							t.Fatal("source write")
						}
					}
					r, e := w.Commit()
					must(e)
					must(w.Close())
					roots = append(roots, r)
					originals = append(originals, b)
					prior = b
				}
				var rootBytes, logicalMap, unionMap int64
				union := map[[32]byte]uint32{}
				var history [][]nativeTemporalLocator3871
				maxPages := 0
				var prevLogical [][32]byte
				var logicalChanges, locatorChanges int
				for g, r0 := range roots {
					r, e := s.VolumeRootAt(r0.Volume, r0.Gen)
					must(e)
					if r.commit != r0.commit || sha256.Sum256(r.raw) != r.commit {
						t.Fatal("native root identity")
					}
					rootBytes += int64(len(r.raw))
					local := map[[32]byte]uint32{}
					var walk func(volRef) error
					walk = func(ref volRef) error {
						if ref.n == 0 {
							return nil
						}
						if old, ok := local[ref.sum]; ok {
							if old != ref.n {
								return fmt.Errorf("map size identity")
							}
							return nil
						}
						b, e := s.casRead(ref.sum)
						if e != nil {
							return e
						}
						if len(b) != int(ref.n) || sha256.Sum256(b) != ref.sum {
							return fmt.Errorf("map digest")
						}
						local[ref.sum] = ref.n
						if old, ok := union[ref.sum]; ok {
							if old != ref.n {
								return fmt.Errorf("map union identity")
							}
						} else {
							union[ref.sum] = ref.n
							unionMap += int64(ref.n)
						}
						if ref.level == volRunLevel {
							_, e := parseVolRun(b, r.geo)
							return e
						}
						n, e := parseVolNode(b, r.geo, int(ref.level))
						if e != nil {
							return e
						}
						if e = walk(n.base); e != nil {
							return e
						}
						for _, k := range n.kids {
							if e = walk(k.ref); e != nil {
								return e
							}
						}
						for _, k := range n.dKids {
							if e = walk(k.ref); e != nil {
								return e
							}
						}
						return nil
					}
					for _, ref := range r.refs() {
						must(walk(ref))
					}
					for _, n := range local {
						logicalMap += int64(n)
					}
					rd, e := s.VolumeOpenReader(r.Volume, r.Gen)
					must(e)
					all := make([]byte, len(originals[g]))
					n, e := rd.ReadAt(all, 0)
					must(e)
					if n != len(all) || !bytes.Equal(all, originals[g]) {
						t.Fatal("full native source")
					}
					row := make([]nativeTemporalLocator3871, len(all)/4096)
					logical := make([][32]byte, len(row))
					maxPages = max(maxPages, len(row))
					for i := range row {
						v, e := rd.view.lookup(uint64(i))
						must(e)
						x := nativeTemporalLocator3871{v.kind, v.log, v.sum, v.off, v.clen}
						row[i] = x
						b := make([]byte, 4096)
						switch v.kind {
						case volZero, volHole:
						case volData:
							p, e := s.casRead(v.sum)
							must(e)
							if len(p) != int(v.clen) || sha256.Sum256(p) != v.sum || int(v.off) > len(p) {
								t.Fatal("native exact locator")
							}
							copy(b, p[v.off:])
						default:
							t.Fatal("native locator kind", v.kind)
						}
						if !bytes.Equal(b, all[i*4096:(i+1)*4096]) {
							t.Fatal("native locator body", g, i)
						}
						logical[i] = sha256.Sum256(b)
						if g == 0 || i >= len(prevLogical) || prevLogical[i] != logical[i] {
							logicalChanges++
						}
						if g == 0 || i >= len(history[g-1]) || history[g-1][i] != x {
							locatorChanges++
						}
					}
					must(rd.Close())
					prevLogical = logical
					history = append(history, row)
				}
				// Real serialized advisory native-locator history, one directory entry per logical page.
				head := []byte("TLR1")
				head = binary.LittleEndian.AppendUint32(head, uint32(len(history)))
				head = binary.LittleEndian.AppendUint32(head, uint32(maxPages))
				for _, g := range history {
					head = binary.LittleEndian.AppendUint32(head, uint32(len(g)))
				}
				var payload []byte
				var offsets []uint32
				records := 0
				for i := 0; i < maxPages; i++ {
					offsets = append(offsets, uint32(len(payload)))
					var prev nativeTemporalLocator3871
					present := false
					for g, rows := range history {
						if i >= len(rows) {
							present = false
							continue
						}
						if !present || rows[i] != prev {
							payload = binary.LittleEndian.AppendUint16(payload, uint16(g))
							payload = encodeLocator3871(payload, rows[i])
							records++
						}
						prev = rows[i]
						present = true
					}
				}
				offsets = append(offsets, uint32(len(payload)))
				wire := append([]byte(nil), head...)
				for _, o := range offsets {
					wire = binary.LittleEndian.AppendUint32(wire, o)
				}
				dataAt := len(wire)
				wire = append(wire, payload...)
				if records != locatorChanges {
					t.Fatal("exact locator changes", records, locatorChanges)
				}
				var lookups int
				for i := 0; i < maxPages; i++ {
					at := dataAt + int(binary.LittleEndian.Uint32(wire[len(head)+4*i:]))
					end := dataAt + int(binary.LittleEndian.Uint32(wire[len(head)+4*(i+1):]))
					var versions []temporalLocatorVersion3871
					for at < end {
						g := binary.LittleEndian.Uint16(wire[at:])
						x, n, e := parseLocator3871(wire[at+2 : end])
						must(e)
						versions = append(versions, temporalLocatorVersion3871{g, x})
						at += 2 + n
					}
					if at != end {
						t.Fatal("serialized locator boundary")
					}
					pos := 0
					var x nativeTemporalLocator3871
					for g, rows := range history {
						if pos < len(versions) && int(versions[pos].g) == g {
							x = versions[pos].loc
							pos++
						}
						if i >= len(rows) {
							continue
						}
						lookups++
						if x != rows[i] {
							t.Fatal("serialized exact native locator history", g, i)
						}
					}
				}
				var compressed bytes.Buffer
				enc, e := zlib.NewWriterLevel(&compressed, 3)
				must(e)
				_, e = enc.Write(wire)
				must(e)
				must(enc.Close())
				z, e := s.Verify(true)
				must(e)
				if !z.OK() {
					t.Fatal(z.Issues)
				}
				t.Logf("actual %s fanout=%d generations=%d logicalPageChanges=%d nativeLocatorChanges=%d exactLookups=%d rootBytes=%d logicalMapBytes=%d uniqueMapBytes=%d uniqueMapNodes=%d locatorWire=%d compressedLocator=%d locatorSHA=%x", suite.name, fan, len(roots), logicalChanges, locatorChanges, lookups, rootBytes, logicalMap, unionMap, len(union), len(wire), compressed.Len(), sha256.Sum256(wire))
			})
		}
	}
}
