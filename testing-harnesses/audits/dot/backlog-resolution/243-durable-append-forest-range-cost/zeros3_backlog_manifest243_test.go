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

type forest243Receipt struct{ Root, Manifest [32]byte }

func forest243Stage(t *testing.T, s *Store, values [][]byte) {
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
func forest243Physical(t *testing.T, path string) (files int, alloc int64) {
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
func TestBacklogManifest243Range(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_243_ROOT")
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
				physicalDir, e := os.MkdirTemp(root, "forest243-")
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
				stFiles0, stAlloc0 := forest243Physical(t, stockDir)
				foFiles0, foAlloc0 := forest243Physical(t, forestDir)
				p := backlog192Store{nodes: make(map[[32]byte][]byte)}
				current := backlog192Root{width: 16}
				written := map[[32]byte]bool{}
				var prior []chunkRef
				var receipts []forest243Receipt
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
							forest243Stage(t, forest, values)
							forestTime += time.Since(at)
						} else {
							forest243Stage(t, stock, [][]byte{b})
							stockTime += time.Since(at)
						}
					}
					receipts = append(receipts, forest243Receipt{rootID, o.manifestSHA256})
				}
				feed(0, size, 0)
				off := size
				for i := 1; i <= steps; i++ {
					n := 256 + (i%8)*256
					feed(off, n, i)
					off += n
				}
				stFiles, stAlloc := forest243Physical(t, stockDir)
				foFiles, foAlloc := forest243Physical(t, forestDir)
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
				forest243ReadPanel(t, stock, forest, receipts, size, filepath.Base(fam))
				t.Logf("family=%s size=%d full_stage=%s forest_stage=%s full_logical=%d forest_logical=%d source_file_delta=%d forest_file_delta=%d native_alloc=%d forest_alloc=%d", filepath.Base(fam), size, stockTime, forestTime, nativeBytes, forestBytes, stFiles-stFiles0, foFiles-foFiles0, stAlloc-stAlloc0, foAlloc-foAlloc0)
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
