package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"
)

type range756 struct {
	off int64
	n   int
}
type piece756 struct {
	row, col, req, dst, n int
	in                    int64
}

// Batch-local request grouping only: no persistent cache or changed proof.
// Validate every range before producing any output, use native row() for all
// requested columns of a stripe row, then scatter into original request order.
func grouped756(r *protReader, qs []range756) ([][]byte, error) {
	out := make([][]byte, len(qs))
	var pieces []piece756
	for j, q := range qs {
		if q.off < 0 || q.n < 0 || q.off > r.g.size || int64(q.n) > r.g.size-q.off {
			return nil, fmt.Errorf("range geometry")
		}
		out[j] = make([]byte, q.n)
		for n := 0; n < q.n; {
			pos := q.off + int64(n)
			col, in := int(pos/r.g.colLen()), pos%r.g.colLen()
			row := int(in / r.g.slice)
			_, hi := r.g.span(col, row)
			take := min(q.n-n, int(hi-in))
			if take <= 0 {
				return nil, fmt.Errorf("empty native piece")
			}
			pieces = append(pieces, piece756{row, col, j, n, take, in % r.g.slice})
			n += take
		}
	}
	sort.Slice(pieces, func(i, j int) bool {
		if pieces[i].row != pieces[j].row {
			return pieces[i].row < pieces[j].row
		}
		return pieces[i].col < pieces[j].col
	})
	for a := 0; a < len(pieces); {
		b := a + 1
		for b < len(pieces) && pieces[b].row == pieces[a].row {
			b++
		}
		var need [protMaxData]int
		nn := 0
		for _, p := range pieces[a:b] {
			if nn == 0 || need[nn-1] != p.col {
				need[nn] = p.col
				nn++
			}
		}
		got, e := r.row(pieces[a].row, need[:nn])
		if e != nil {
			return nil, e
		}
		for _, p := range pieces[a:b] {
			src := got[p.col]
			if p.in < 0 || p.in+int64(p.n) > int64(len(src)) {
				return nil, fmt.Errorf("native row coverage")
			}
			copy(out[p.req][p.dst:p.dst+p.n], src[p.in:p.in+int64(p.n)])
		}
		a = b
	}
	return out, nil
}
func TestBacklogProtHelper760(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_760_ROOT")
	for _, fam := range []string{"A", "B"} {
		t.Run(fam, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, "ext94", "tree"+fam, "bin", "zeros3"))
			if e != nil {
				t.Fatal(e)
			}
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			p, e := s.newPackBuilder(tierHot, nil, 128)
			if e != nil {
				t.Fatal(e)
			}
			seen := map[[32]byte]bool{}
			for off := 0; off+65536 <= len(raw) && off < 8<<20; off += 65536 {
				b := raw[off : off+65536]
				h := sha256.Sum256(b)
				if !seen[h] {
					seen[h] = true
					p.Add(h, b)
				}
			}
			file, entries, e := p.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, e := s.publishPack(tierHot, file, entries)
			if e != nil {
				t.Fatal(e)
			}
			original, e := os.ReadFile(info.path)
			if e != nil {
				t.Fatal(e)
			}
			if _, es, e := verifyPackFile(info.path); e != nil || len(es) != len(entries) {
				t.Fatal("native source proof", e)
			}
			for _, slice := range []int64{16384, 65536} {
				t.Run(fmt.Sprintf("slice=%d", slice), func(t *testing.T) {
					g := protGeom{k: 8, m: 2, slice: slice, size: int64(len(original))}
					if !g.valid() {
						t.Fatal("geometry")
					}
					f, e := os.CreateTemp(s.root, "local-columns-")
					if e != nil {
						t.Fatal(e)
					}
					defer os.Remove(f.Name())
					defer f.Close()
					offsets := make([]int64, g.k+g.m)
					for j := 1; j < len(offsets); j++ {
						offsets[j] = offsets[j-1] + g.colBytes(j-1)
					}
					var st protEncodeStats
					proof, e := protEncode(bytes.NewReader(original), info.id, g, &st, func(j int, off int64, b []byte) error { _, e := f.WriteAt(b, offsets[j]+off); return e }, func(j int, off int64, b []byte) error { _, e := f.WriteAt(b, offsets[g.k+j]+off); return e })
					if e != nil {
						t.Fatal(e)
					}
					if e = f.Sync(); e != nil {
						t.Fatal(e)
					}
					for _, loss := range []int{0, 1, 2} {
						t.Run(fmt.Sprintf("loss=%d", loss), func(t *testing.T) {
							fresh := func() *protReader {
								r := &protReader{g: g, id: info.id, src: make([][]protSource, g.k+g.m), sums: proof, cache: map[[2]int][]byte{}}
								for j := range r.src {
									if j >= loss {
										r.src[j] = []protSource{{f, offsets[j]}}
									}
								}
								return r
							}
							// Unknown-digest reconstructed output may be returned by the
							// existing native algorithm, but it must never become a
							// newly trusted helper. This uses only the local fixture.
							if loss == 1 {
								r := fresh()
								r.sums = append([][][32]byte(nil), proof...)
								r.sums[0] = nil
								hc := &helper760{r: r, helpers: map[[2]int][]byte{}, requestCap: 96, helperCap: 32}
								b := make([]byte, 1024)
								if n, e := hc.ReadAt(b, 0); e != nil || n != len(b) || !bytes.Equal(b, original[:len(b)]) {
									t.Fatal("unknown-proof ordinary protected read", n, e)
								}
								if hc.slice(0, 0) != nil {
									t.Fatal("unknown-digest output became helper")
								}
							}
							// Complete protected original identity for each admitted geometry/loss.
							rd := fresh()
							whole := make([]byte, len(original))
							if n, e := rd.ReadAt(whole, 0); e != nil || n != len(whole) || !bytes.Equal(whole, original) {
								t.Fatal("full protected source", n, e)
							}
							rng := rand.New(rand.NewPCG(756, uint64(slice+int64(loss))))
							for _, profile := range []string{"random", "paired-stripe", "clustered", "sequential"} {
								var qs []range756
								switch profile {
								case "random":
									for j := 0; j < 256; j++ {
										n := 1024 + rng.IntN(4096)
										qs = append(qs, range756{rng.Int64N(g.size - int64(n)), n})
									}
								case "paired-stripe":
									for j := 0; j < 128; j++ {
										row := rng.IntN(min(g.slices(0), g.slices(1)))
										for c := 0; c < 2; c++ {
											lo, hi := g.span(c, row)
											n := min(1024, int(hi-lo))
											if n > 0 {
												qs = append(qs, range756{int64(c)*g.colLen() + lo, n})
											}
										}
									}
									rng.Shuffle(len(qs), func(i, j int) { qs[i], qs[j] = qs[j], qs[i] })
								case "clustered":
									for j := 0; j < 256; j++ {
										c := j % 2
										row := rng.IntN(min(16, g.slices(c)))
										lo, hi := g.span(c, row)
										n := min(2048, int(hi-lo))
										qs = append(qs, range756{int64(c)*g.colLen() + lo, n})
									}
								case "sequential":
									for j := 0; j < 256; j++ {
										off := int64(j * 4096)
										if off+4096 <= g.size {
											qs = append(qs, range756{off, 4096})
										}
									}
								}
								for rep := 0; rep < 3; rep++ {
									for arm := 0; arm < 3; arm++ {
										mode := (rep + arm) % 3
										r := fresh()
										runtime.GC()
										var a, b runtime.MemStats
										runtime.ReadMemStats(&a)
										at := time.Now()
										var out [][]byte
										hc := &helper760{r: r, helpers: map[[2]int][]byte{}, requestCap: 96, helperCap: 32}
										if mode == 2 {
											hc.requestCap, hc.helperCap = 64, 64
										}
										out = make([][]byte, len(qs))
										for j, q := range qs {
											out[j] = make([]byte, q.n)
											var n int
											var e error
											if mode == 0 {
												n, e = r.ReadAt(out[j], q.off)
											} else {
												n, e = hc.ReadAt(out[j], q.off)
											}
											if e != nil || n != q.n {
												t.Fatal(n, e)
											}
											if len(r.cache)+len(hc.helpers) > protReadCache {
												t.Fatal("cache bound exceeded")
											}
										}
										wall := time.Since(at)
										runtime.ReadMemStats(&b)
										for j, q := range qs {
											if !bytes.Equal(out[j], original[q.off:q.off+int64(q.n)]) {
												t.Fatal("exact selected range", j, q)
											}
										}
										t.Logf("helper760 family=%s slice=%d loss=%d profile=%s mode=%d rep=%d requests=%d read=%d alloc=%d wall=%s hits=%d", fam, slice, loss, profile, mode, rep, len(qs), r.read, b.TotalAlloc-a.TotalAlloc, wall, hc.hits)
									}
								}
							}
						})
					}
				})
			}
		})
	}
}
