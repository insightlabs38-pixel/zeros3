package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMA1451SparseNativeTrainerReach(t *testing.T) {
	root := os.Getenv("MA1451_WORKSPACE")
	if root == "" {
		t.Fatal("set MA1451_WORKSPACE")
	}
	archives := []struct{ name, path, sum string }{
		{"curl", "lr464/corpus/curl-8.20.0.tar.gz", "fc5819cad3f9f5482669adcdc49a782c15f36d2a0715b395b06d9173593d2dc0"},
		{"jq", "lr464/corpus/jq-1.7.1.tar.gz", "fc75b1824aba7a954ef0886371d951c3bf4b6e0a921d1aefc553f309702d6ed1"},
		{"pingora", "lr442/inputs/pingora-0.6.0.tar.gz", "4e4741e5781d36526f97f65595db05db382368f56b90783e8d40a38a3ab54726"},
		{"libpng", "lr442/inputs/libpng-1.6.51.tar.gz", "b1872484c1c5c70acc79cbb15fb366df954fa8d5dacbe7f729d858902d17933c"},
	}
	type rec struct {
		c compactCandidate
		b []byte
	}
	rows := func(data [][]byte) []rec {
		var out []rec
		have := map[[32]byte]bool{}
		for _, d := range data {
			if len(d) == 0 {
				continue
			}
			c := newCDCChunker(bytes.NewReader(d))
			for {
				x, e := c.nextView()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.Sum256(x)
				if have[h] {
					continue
				}
				have[h] = true
				out = append(out, rec{compactCandidate{sum: h, size: int64(len(x))}, bytes.Clone(x)})
			}
			c.release()
		}
		return out
	}
	sparse, large, empty, bypassed, all := 0, 0, 0, 0, 0
	for _, g := range archives {
		data, e := os.ReadFile(filepath.Join(root, g.path))
		mustOK(t, e)
		if fmt.Sprintf("%x", sha256.Sum256(data)) != g.sum {
			t.Fatal("archive pin mismatch")
		}
		zr, e := gzip.NewReader(bytes.NewReader(data))
		mustOK(t, e)
		tr := tar.NewReader(zr)
		var short, extracted [][]byte
		for {
			f, e := tr.Next()
			if e == io.EOF {
				break
			}
			mustOK(t, e)
			if !f.FileInfo().Mode().IsRegular() || f.Size <= 0 || f.Size > 1<<20 {
				continue
			}
			b, e := io.ReadAll(tr)
			mustOK(t, e)
			extracted = append(extracted, b)
			if len(b) >= 128 && len(b) <= 4096 && len(short) < 64 {
				short = append(short, b)
			}
		}
		mustOK(t, zr.Close())
		for _, opt := range []struct {
			name string
			src  [][]byte
		}{
			{"opaque", [][]byte{data}},
			{"opaque-with-sidecars", append(append([][]byte{}, short...), data)},
			{"extracted", extracted},
		} {
			rs := rows(opt.src)
			for _, target := range []int64{1 << 20, 2 << 20, 4 << 20} {
				var cs []compactCandidate
				id := map[[32]byte][]byte{}
				var size int64
				flush := func() {
					if len(cs) == 0 {
						return
					}
					top := min(nativeDictMaxBytes, int(max(packDictMaxBytes, size/16)))
					sample := 4 << 20
					if top > packDictMaxBytes {
						sample = min(32<<20, max(4<<20, 64*top))
					}
					// Reproduce the stock inexpensive early worth gate before asking
					// whether COVER would choose a sparse or dense workspace.
					probeBudget := min(nativeDictProbeMax, max(nativeDictProbeMin, int(size/8)))
					pk := min(nativeDictProbeRecords, len(cs))
					seenProbe, worth := 0, false
					for i := range pk {
						b := id[cs[(2*i+1)*len(cs)/(2*pk)].sum]
						if len(b) == 0 {
							continue
						}
						x := b[:min(len(b), 1<<nativeBlockLog, probeBudget-seenProbe)]
						if len(x) == 0 {
							break
						}
						worth = worth || lzrcWorthTrying(x)
						seenProbe += len(x)
					}
					n := 0
					if worth {
						orig := nativeDictSample(cs, func(h [32]byte) ([]byte, error) { return id[h], nil }, sample)
						for _, r := range orig {
							n += len(r)
						}
					}
					typ := "small-target"
					if top > packDictMaxBytes {
						large++
						typ = "dense"
						if !worth {
							bypassed++
							typ = "bypass-early"
						} else if n < 1024 {
							empty++
							typ = "empty"
						} else if n <= 128<<10 {
							sparse++
							typ = "sparse"
						}
					}
					t.Logf("MA1451 nominal=%d family=%s shape=%s pack_logical=%d rows=%d training=%d cap=%d route=%s", target, g.name, opt.name, size, len(cs), n, top, typ)
					all++
					cs = nil
					clear(id)
					size = 0
				}
				for _, r := range rs {
					if size > 0 && size+r.c.size > target {
						flush()
					}
					cs = append(cs, r.c)
					id[r.c.sum] = r.b
					size += r.c.size
				}
				flush()
			}
		}
	}
	t.Logf("MA1451 total groups=%d large_context=%d sparse=%d training_empty=%d bypassed=%d", all, large, sparse, empty, bypassed)
	if all == 0 || large == 0 || bypassed == 0 {
		t.Fatal("coverage of target routes was incomplete")
	}
}
