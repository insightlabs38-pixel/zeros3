package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type forest240Receipt struct{ Root, Manifest [32]byte }

func forest240Stage(t *testing.T, s *Store, values [][]byte) {
	t.Helper()
	done := s.beginOp()
	defer done()
	k := s.newComponentSink()
	defer k.Abort()
	for _, v := range values {
		if e := k.add(sha256.Sum256(v), v); e != nil {
			t.Fatal(e)
		}
	}
	if e := k.Flush(); e != nil {
		t.Fatal(e)
	}
}
func forest240Physical(t *testing.T, path string) (files int, alloc int64) {
	t.Helper()
	e := filepath.WalkDir(path, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type().IsRegular() {
			files++
			alloc += allocatedBytes(p)
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return
}
func TestBacklogManifest240Durable(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_240_ROOT")
	for _, fam := range []string{"ingest84/corpus/real-cldr-crd-concat", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"} {
		raw, e := os.ReadFile(filepath.Join(root, fam))
		if e != nil {
			t.Fatal(e)
		}
		for _, size := range []int{8 << 20, 128 << 20} {
			t.Run(fmt.Sprintf("%s/%d", filepath.Base(fam), size), func(t *testing.T) {
				const steps = 128
				body := make([]byte, size+steps*2048)
				for off := 0; off < len(body); {
					off += copy(body[off:], raw)
				}
				nativeDir := t.TempDir()
				s, e := OpenStore(nativeDir)
				if e != nil {
					t.Fatal(e)
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				physicalDir, e := os.MkdirTemp(root, "forest240-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(physicalDir)
				stockDir, forestDir := filepath.Join(physicalDir, "stock"), filepath.Join(physicalDir, "forest")
				stock, e := OpenStore(stockDir)
				if e != nil {
					t.Fatal(e)
				}
				forest, e := OpenStore(forestDir)
				if e != nil {
					t.Fatal(e)
				}
				stFiles0, stAlloc0 := forest240Physical(t, stockDir)
				foFiles0, foAlloc0 := forest240Physical(t, forestDir)
				p := backlog192Store{nodes: make(map[[32]byte][]byte)}
				current := backlog192Root{width: 16}
				written := map[[32]byte]bool{}
				var prior []chunkRef
				var receipts []forest240Receipt
				var nativeBytes, forestBytes int64
				var stockTime, forestTime time.Duration
				feed := func(off, n, i int) {
					done := s.beginOp()
					o, e := s.appendObject(appendRequest{bucket: "b", key: "log", off: int64(off), size: int64(n), id: fmt.Sprint(i)}, bytes.NewReader(body[off:off+n]))
					done()
					if e != nil {
						t.Fatal(e)
					}
					m, b, e := s.readManifestSHA(o.manifestUUID, o.manifestSHA256)
					if e != nil {
						t.Fatal(e)
					}
					st := s.appendStates.get(o.manifestSHA256)
					if st == nil {
						t.Fatal("append state")
					}
					if current.sealedRows > 0 && !slices.Equal(prior[:current.sealedRows], m.Chunks[:current.sealedRows]) {
						t.Fatal("stable prefix")
					}
					prior = m.Chunks
					meta := m
					meta.Chunks = nil
					hdr, e := json.Marshal(meta)
					if e != nil {
						t.Fatal(e)
					}
					r, e := p.advance(current, hdr, m.Chunks[current.sealedRows:], uint64(st.stable))
					if e != nil {
						t.Fatal(e)
					}
					encoded := backlog192EncodeRoot(r)
					rootID := sha256.Sum256(encoded)
					current, e = backlog192DecodeRoot(encoded, rootID)
					if e != nil {
						t.Fatal(e)
					}
					ids := make([][32]byte, 0)
					for id := range p.nodes {
						if !written[id] {
							ids = append(ids, id)
						}
					}
					slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
					values := make([][]byte, 0, len(ids)+1)
					for _, id := range ids {
						v := p.nodes[id]
						values = append(values, v)
						written[id] = true
						forestBytes += int64(len(v))
					}
					values = append(values, encoded)
					forestBytes += int64(len(encoded))
					nativeBytes += int64(len(b))
					// Same physical medium and per-append durability boundary in both lanes.
					for _, isForest := range []bool{i%2 == 0, i%2 != 0} {
						at := time.Now()
						if isForest {
							forest240Stage(t, forest, values)
							forestTime += time.Since(at)
						} else {
							forest240Stage(t, stock, [][]byte{b})
							stockTime += time.Since(at)
						}
					}
					receipts = append(receipts, forest240Receipt{rootID, o.manifestSHA256})
				}
				feed(0, size, 0)
				off := size
				for i := 1; i <= steps; i++ {
					n := 256 + (i%8)*256
					feed(off, n, i)
					off += n
				}
				stFiles, stAlloc := forest240Physical(t, stockDir)
				foFiles, foAlloc := forest240Physical(t, forestDir)
				// Reference roots remain trusted outside the store. Both sets retain every
				// version, exactly the same retention model; no claim about native GC.
				rb, e := json.Marshal(receipts)
				if e != nil {
					t.Fatal(e)
				}
				receiptFile, e := os.Create(filepath.Join(physicalDir, "roots.json"))
				if e != nil {
					t.Fatal(e)
				}
				if _, e = receiptFile.Write(rb); e != nil {
					t.Fatal(e)
				}
				if e = receiptFile.Sync(); e != nil {
					t.Fatal(e)
				}
				if e = receiptFile.Close(); e != nil {
					t.Fatal(e)
				}
				if e = stock.Close(); e != nil {
					t.Fatal(e)
				}
				if e = forest.Close(); e != nil {
					t.Fatal(e)
				}
				stock, e = OpenStore(stockDir)
				if e != nil {
					t.Fatal(e)
				}
				defer stock.Close()
				forest, e = OpenStore(forestDir)
				if e != nil {
					t.Fatal(e)
				}
				defer forest.Close()
				rb, e = os.ReadFile(filepath.Join(physicalDir, "roots.json"))
				if e != nil {
					t.Fatal(e)
				}
				receipts = nil
				if e = json.Unmarshal(rb, &receipts); e != nil || len(receipts) != steps+1 {
					t.Fatal(e)
				}
				p.nodes = nil
				p.durableLoad = forest.casRead
				for _, receipt := range receipts {
					original, e := stock.casRead(receipt.Manifest)
					if e != nil || sha256.Sum256(original) != receipt.Manifest {
						t.Fatal("full record", e)
					}
					encoded, e := forest.casRead(receipt.Root)
					if e != nil {
						t.Fatal(e)
					}
					r, e := backlog192DecodeRoot(encoded, receipt.Root)
					if e != nil {
						t.Fatal(e)
					}
					rows, e := p.all(r)
					if e != nil {
						t.Fatal(e)
					}
					var m manifestV1
					if e = json.Unmarshal(r.meta, &m); e != nil {
						t.Fatal(e)
					}
					m.Chunks = rows
					canonical, e := s.marshalManifest(m)
					if e != nil || sha256.Sum256(canonical) != receipt.Manifest || !bytes.Equal(canonical, original) {
						t.Fatal("canonical native manifest identity", e)
					}
				}
				t.Logf("family=%s bytes=%d commits=%d native_logical=%d forest_logical=%d full_stage=%s forest_stage=%s native_files=%d forest_files=%d native_alloc=%d forest_alloc=%d durable_node_reads=%d", filepath.Base(fam), size, len(receipts), nativeBytes, forestBytes, stockTime, forestTime, stFiles-stFiles0, foFiles-foFiles0, stAlloc-stAlloc0, foAlloc-foAlloc0, p.readNodes)
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s, e = OpenStore(nativeDir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				_, m, e := s.headServed("b", "log")
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, int64(off))
				if e != nil || !bytes.Equal(got, body[:off]) {
					t.Fatal("native body", e)
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal(e, v.Issues)
				}
			})
		}
	}
}
