package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func smallGearCut3966(d []byte) int {
	d = d[:min(len(d), cdcMaxChunkSize)]
	var h uint64
	for i, b := range d {
		h = h<<1 + gearTable[b]
		n := i + 1
		if n < 8192 {
			continue
		}
		mask := uint64((1 << 15) - 1)
		if n >= 32768 {
			mask = (1 << 14) - 1
		}
		if h&mask == 0 {
			return n
		}
	}
	return len(d)
}
func TestBacklogNativeCrossStoreChunkProfile3966(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	input := map[string][]byte{"engine.go": b, "other.go": b[1048576:6291456], "small.go": b[:65536]}
	host := t.TempDir()
	for p, data := range input {
		must(os.WriteFile(filepath.Join(host, p), data, 0644))
	}
	ingest := func(s *Store, mode string) *FileTreeRoot {
		w, e := s.fileTreeNew()
		must(e)
		for _, p := range []string{"engine.go", "other.go", "small.go"} {
			data := input[p]
			op := FileTreeOp{Op: "put", Path: "/" + p}
			if mode == "ordinary" {
				op.File = filepath.Join(host, p)
			} else {
				batch := s.newCASBatch()
				for len(data) > 0 {
					n := findCDCBoundary(data)
					if mode == "narrow" {
						n = smallGearCut3966(data)
					}
					if n <= 0 || n > len(data) {
						t.Fatal("boundary")
					}
					h, e := batch.Add(data[:n])
					must(e)
					op.Chunks = append(op.Chunks, FileTreePiece{SHA256: fmt.Sprintf("%x", h), Length: int64(n)})
					data = data[n:]
				}
				must(batch.Flush())
				batch.Abort()
			}
			must(w.Apply(&op))
		}
		root, e := w.Commit()
		must(e)
		must(w.Close())
		s.sealSegments()
		return root
	}
	verify := func(s *Store, root *FileTreeRoot) map[[32]byte]int64 {
		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		defer r.Close()
		seen := map[[32]byte]int64{}
		for p, b := range input {
			f, e := r.Open("/" + p)
			must(e)
			h := sha256.New()
			n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
			must(e)
			if n != int64(len(b)) || fmt.Sprintf("%x", h.Sum(nil)) != fmt.Sprintf("%x", sha256.Sum256(b)) {
				t.Fatal("exact native file")
			}
			ex, e := r.st.view.extents(f.Info.Ino, 0, f.Info.Size)
			must(e)
			for _, x := range ex {
				x.chunks(func(h [32]byte, n int64) {
					if v, ok := seen[h]; ok && v != n {
						t.Fatal("length")
					}
					seen[h] = n
				})
			}
		}
		return seen
	}
	src, e := OpenStore(t.TempDir())
	must(e)
	defer src.Close()
	root := ingest(src, "ordinary")
	data := verify(src, root)
	needs, e := src.ftNeeds(root, nil)
	must(e)
	var full bytes.Buffer
	receipt, e := src.FileTreeBundleExport(root.Tree, root.Gen, 0, &full)
	must(e)
	if int64(full.Len()) != receipt.BundleBytes {
		t.Fatal("bundle accounting")
	}
	for _, mode := range []string{"ordinary", "stock-explicit", "narrow"} {
		t.Run(mode, func(t *testing.T) {
			dst, e := OpenStore(t.TempDir())
			must(e)
			defer dst.Close()
			old := ingest(dst, mode)
			targetData := verify(dst, old)
			var dataMissing, bytesMissing, closureMissing int64
			for h, n := range data {
				if x, ok := targetData[h]; ok {
					if x != n {
						t.Fatal("named geometry")
					}
				} else {
					dataMissing++
					bytesMissing += n
				}
			}
			for _, n := range needs {
				v, e := dst.casStat(n.sha)
				if os.IsNotExist(e) {
					closureMissing++
				} else {
					must(e)
					if v != int64(n.length) {
						t.Fatal("existing length")
					}
				}
			}
			before, e := dst.Usage(UsageOptions{})
			must(e)
			got, e := dst.FileTreeBundleImport(bytes.NewReader(full.Bytes()), false)
			must(e)
			if got.Root.Commitment() != root.Commitment() || got.ChunksNew != closureMissing {
				t.Fatal("bundle named reuse accounting", got.ChunksNew, closureMissing)
			}
			verify(dst, old)
			verify(dst, got.Root)
			dst.sealSegments()
			after, e := dst.Usage(UsageOptions{})
			must(e)
			v, e := dst.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			if mode == "ordinary" && dataMissing != 0 {
				t.Fatal("stock ordinary compatibility")
			}
			t.Logf("mode=%s sourceData=%d targetData=%d missingData=%d missingDataBytes=%d closureMissing=%d actualNew=%d wire=%d allocatedGrowth=%d", mode, len(data), len(targetData), dataMissing, bytesMissing, closureMissing, got.ChunksNew, got.BundleBytes, after.Allocated-before.Allocated)
		})
	}
}
