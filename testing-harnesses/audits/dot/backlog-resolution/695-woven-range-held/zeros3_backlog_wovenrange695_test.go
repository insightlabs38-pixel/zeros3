package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func woven695Store(t *testing.T, s *Store, files map[string][]byte) (*FileTreeRoot, VolumeCommitStats) {
	f, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	for name, data := range files {
		h, e := f.OpenFile(name, os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		n, e := h.WriteAt(data, 0)
		if e != nil || n != len(data) {
			t.Fatal("native carrier", n, e)
		}
		if e = h.Close(); e != nil {
			t.Fatal(e)
		}
	}
	r, e := f.Commit()
	if e != nil {
		t.Fatal(e)
	}
	return r, f.LastCommit()
}
func woven695Read(t *testing.T, r io.ReaderAt, off, n int64) []byte {
	b := make([]byte, n)
	nn, e := r.ReadAt(b, off)
	if e != nil && e != io.EOF || nn != len(b) {
		t.Fatal("native range", off, n, nn, e)
	}
	return b
}
func TestBacklogNativeCrossLayoutRange695(t *testing.T) {
	src := os.Getenv("ZEROS3_BACKLOG_695_DIR")
	base := woven677Load(t, filepath.Join(src, "base-subset.safetensors"))
	target := woven677Load(t, filepath.Join(src, "instruct-subset.safetensors"))
	if len(base) != len(target) {
		t.Fatal("pairs")
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	host := t.TempDir()
	woven677Write(t, filepath.Join(host, "full"), base, 1)
	a, e := s.CheckpointSave(filepath.Join(host, "full"), "", 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	woven677Write(t, filepath.Join(host, "woven"), base, 8)
	b, e := s.CheckpointSave(filepath.Join(host, "woven"), a.Root.Tree, 0, nil, false, false)
	if e != nil {
		t.Fatal(e)
	}
	c, e := s.CheckpointOpen(b.Root.Tree, b.Root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer c.Close()
	if !c.r.root.woven {
		t.Fatal("source not native woven")
	}
	tensors := map[string]CheckpointTensor{}
	for _, x := range c.Tensors() {
		tensors[x.Name] = x
	}
	// Select the smallest and largest complete paired tensor, rather than only a convenient shape.
	smallest, largest := 0, 0
	for i, x := range target {
		if len(x.data) < len(target[smallest].data) {
			smallest = i
		}
		if len(x.data) > len(target[largest].data) {
			largest = i
		}
	}
	for _, i := range []int{smallest, largest} {
		x := target[i]
		srcx := base[i]
		if srcx.name != x.name || srcx.rows != x.rows || srcx.cols != x.cols {
			t.Fatal("paired schema")
		}
		tensor := tensors[x.name]
		for _, ranks := range []int{4, 16} {
			rank := ranks/2 - 1
			c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
			width := (c1 - c0) * x.elem
			want := woven679Box(x, c0, c1)
			predictWant := woven679Box(srcx, c0, c1)
			for _, tile := range []int{16 << 10, 128 << 10} {
				t.Run(fmt.Sprintf("%s/r%d/tile%d", x.name, ranks, tile), func(t *testing.T) {
					rowsPer := max(1, tile/width)
					tileBytes := rowsPer * width
					var carrier, index []byte
					start := time.Now()
					for r0 := 0; r0 < x.rows; r0 += rowsPer {
						r1 := min(x.rows, r0+rowsPer)
						from, to := r0*width, r1*width
						var p bytes.Buffer
						if e := c.Write(&p, &tensor, []int64{int64(r0), int64(c0)}, []int64{int64(r1), int64(c1)}); e != nil {
							t.Fatal(e)
						}
						if !bytes.Equal(p.Bytes(), predictWant[from:to]) {
							t.Fatal("source exact")
						}
						direct := encodeArchiveBlock(want[from:to], archGzip)
						res := encodeArchiveBlock(woven679Residual(p.Bytes(), want[from:to], 1), archGzip)
						use := res
						use.typ = 1
						if res.stored >= direct.stored {
							use = direct
							use.typ = 0
						}
						use.off = int64(len(carrier))
						use.first = uint64(r0)
						use.count = uint32(r1 - r0)
						carrier = append(carrier, use.data...)
						index = use.archiveRow.append(index)
						sum := sha256.Sum256(want[from:to])
						index = append(index, sum[:]...)
					}
					encode := time.Since(start)
					plain, ps := woven695Store(t, s, map[string][]byte{"plain": want})
					delta, ds := woven695Store(t, s, map[string][]byte{"carrier": carrier, "index": index})
					pr, e := s.FileTreeOpenReader(plain.Tree, plain.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer pr.Close()
					dr, e := s.FileTreeOpenReader(delta.Tree, delta.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer dr.Close()
					pf, e := pr.Open("plain")
					if e != nil {
						t.Fatal(e)
					}
					df, e := dr.Open("carrier")
					if e != nil {
						t.Fatal(e)
					}
					ix, e := dr.Open("index")
					if e != nil {
						t.Fatal(e)
					}
					loaded := woven695Read(t, ix, 0, int64(len(index)))
					if !bytes.Equal(loaded, index) {
						t.Fatal("persistent directory")
					}
					const entry = archiveRowSize + 32
					var srcBytes, storedBytes int64
					readDelta := func(off, n int64) []byte {
						out := make([]byte, 0, n)
						for off < int64(len(want)) && n > 0 {
							j := off / int64(tileBytes)
							b := loaded[j*entry : (j+1)*entry]
							row := parseArchiveRow(b[:archiveRowSize])
							z := woven695Read(t, df, row.off, row.stored)
							storedBytes += row.stored
							if sha256.Sum256(z) != row.sha {
								t.Fatal("stored tile digest")
							}
							data, e := decodeArchiveBlock(&row, z)
							if e != nil {
								t.Fatal(e)
							}
							if row.typ == 1 {
								var p bytes.Buffer
								lo, hi := int64(row.first), int64(row.first)+int64(row.count)
								if e = c.Write(&p, &tensor, []int64{lo, int64(c0)}, []int64{hi, int64(c1)}); e != nil {
									t.Fatal(e)
								}
								srcBytes += int64(p.Len())
								data = woven679Restore(p.Bytes(), data, 1)
							}
							sum := sha256.Sum256(data)
							if !bytes.Equal(sum[:], b[archiveRowSize:]) {
								t.Fatal("original tile digest")
							}
							at := off - j*int64(tileBytes)
							k := min(n, int64(len(data))-at)
							if k <= 0 {
								t.Fatal("coverage")
							}
							out = append(out, data[at:at+k]...)
							off += k
							n -= k
						}
						return out
					}
					if !bytes.Equal(readDelta(0, int64(len(want))), want) {
						t.Fatal("whole native residual reconstruction")
					}
					t.Logf("woven_range695 tensor=%s ranks=%d tile=%d target=%d carrier=%d index=%d plain_new_blocks=%d delta_new_blocks=%d plain_nodes=%d delta_nodes=%d encode=%s", x.name, ranks, tile, len(want), len(carrier), len(index), ps.BlockBytes, ds.BlockBytes, ps.NodeBytes, ds.NodeBytes, encode)
					for _, request := range []int64{4096, 65536, int64(len(want))} {
						for _, mode := range []string{"plain", "delta"} {
							srcBytes, storedBytes = 0, 0
							count := 32
							if request == int64(len(want)) {
								count = 1
							}
							request = min(request, int64(len(want)))
							runtime.GC()
							var am, bm runtime.MemStats
							runtime.ReadMemStats(&am)
							at := time.Now()
							for q := 0; q < count; q++ {
								off := int64(q*37139) % (int64(len(want)) - request + 1)
								var got []byte
								if mode == "plain" {
									got = woven695Read(t, pf, off, request)
									storedBytes += request
								} else {
									got = readDelta(off, request)
								}
								if !bytes.Equal(got, want[off:off+request]) {
									t.Fatal("selected native original", mode, off, request)
								}
							}
							runtime.ReadMemStats(&bm)
							t.Logf("woven_range695 tensor=%s ranks=%d tile=%d mode=%s request=%d count=%d source_logical=%d carrier_logical=%d wall=%s alloc=%d", x.name, ranks, tile, mode, request, count, srcBytes, storedBytes, time.Since(at), bm.TotalAlloc-am.TotalAlloc)
						}
					}
				})
			}
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("native deep all retained roots", e, v.Issues)
	}
}
