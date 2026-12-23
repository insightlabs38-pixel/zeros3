package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func prot225StockEncode(f io.ReaderAt, id string, g protGeom, st *protEncodeStats, data func(j int, off int64, b []byte) error, parity func(i int, off int64, b []byte) error) ([][][32]byte, error) {
	entries, sum, err := readPackLayout(f, g.size)
	if err != nil {
		return nil, err
	}
	if hex.EncodeToString(sum[:]) != id {
		return nil, errors.New("protect: the pack names another id")
	}
	proof := newPackBodyProof(id, entries)
	sums := make([][][32]byte, g.k+g.m)
	longest := g.colBytes(0)
	window := longest
	if g.m > 0 {
		window = min(longest, max(g.slice, protWindow/int64(g.m)/g.slice*g.slice))
	}
	acc := make([][]byte, g.m)
	for i := range acc {
		acc[i] = make([]byte, window)
	}
	run := max(g.slice, 256<<10/g.slice*g.slice) // read several slices at once
	buf := make([]byte, min(run, longest))
	for lo := int64(0); lo < longest; lo += window {
		hi := min(lo+window, longest)
		for i := range acc {
			acc[i] = acc[i][:hi-lo]
			clear(acc[i])
		}
		for j := range g.k {
			// The first window is the proving pass and reads whole columns; later ones read their part again.
			from, to := lo, min(hi, g.colBytes(j))
			if lo == 0 {
				to = g.colBytes(j)
			}
			for off := from; off < to; off += run {
				b := buf[:min(run, to-off)]
				pos := int64(j)*g.colLen() + off
				if _, err := f.ReadAt(b, pos); err != nil {
					return nil, fmt.Errorf("protect: reading the pack: %w", err)
				}
				st.ReadBytes += int64(len(b))
				for s := int64(0); s < int64(len(b)); s += g.slice {
					d := sha256.Sum256(b[s:min(s+g.slice, int64(len(b)))])
					if lo == 0 {
						sums[j] = append(sums[j], d)
					} else if sums[j][(off+s)/g.slice] != d {
						return nil, errProtDamaged
					}
				}
				if lo == 0 {
					proof.Write(b[:max(0, min(int64(len(b)), g.size-packFooterSize-pos))])
					if err := data(j, off, b); err != nil {
						return nil, err
					}
				}
				if off < hi {
					for i := range acc {
						protFold(acc[i], i, off-lo, b)
					}
				}
			}
			for i := range acc { // a short column is zeros from its end on
				if end := max(0, to-lo); end < hi-lo {
					for range i {
						protDouble(acc[i][end:])
					}
				}
			}
		}
		if lo == 0 && !proof.ok() {
			return nil, errProtDamaged
		}
		for i := range acc {
			for s := int64(0); s < hi-lo; s += g.slice {
				sums[g.k+i] = append(sums[g.k+i], sha256.Sum256(acc[i][s:min(s+g.slice, hi-lo)]))
			}
			if err := parity(i, lo, acc[i]); err != nil {
				return nil, err
			}
		}
	}
	return sums, nil
}

type prot225Counting struct {
	io.ReaderAt
	n int64
}

func (c *prot225Counting) ReadAt(b []byte, off int64) (int, error) {
	n, e := c.ReaderAt.ReadAt(b, off)
	c.n += int64(n)
	return n, e
}

func TestBacklogProt225NativeAgainstStock(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_225_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := os.ReadFile(filepath.Join(root, "ext94/exact-image-cache/a3.ext4.gz"))
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"rooted-mixed", "rooted-random", "rooted-dense", "nonrooted-mixed"} {
		t.Run(mode, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			var comp *packCompressor
			if mode == "nonrooted-mixed" {
				comp = newPackCompressor()
			}
			b, e := s.newPackBuilderAs(tierHot, comp, 1200, true)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Abort()
			rng := rand.New(rand.NewPCG(222, 1))
			added := 0
			n := 0
			for added < 80<<20 {
				size := (23 + rng.IntN(89)) << 10
				if mode == "rooted-dense" {
					size = (1 + rng.IntN(3)) << 10
				}
				data := make([]byte, size)
				if mode != "rooted-random" && mode != "rooted-dense" && added < len(raw)+len(gz)-size {
					src, off := raw, added
					if off+size > len(raw) {
						src, off = gz, added-len(raw)
						if off < 0 {
							off = 0
						}
					}
					if off+size <= len(src) {
						copy(data, src[off:off+size])
					} else {
						for i := range data {
							data[i] = byte(rng.Uint32())
						}
					}
				} else {
					for i := range data {
						data[i] = byte(rng.Uint32())
					}
				}
				sum := sha256.Sum256(data)
				b.Add(sum, data)
				added += len(data)
				n++
			}
			path, entries, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, checked, e := verifyPackFile(path)
			if e != nil || len(entries) != len(checked) {
				t.Fatal(e)
			}
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			fi, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			if _, ok := packRootOf(entries); ok != (mode != "nonrooted-mixed") {
				t.Fatal("rooted mode mismatch", mode)
			}
			t.Logf("family=%s logical=%d count=%d pack=%d id=%s", mode, added, n, fi.Size(), info.id)
			for _, g := range []protGeom{{k: 4, m: 2, slice: 64 << 10, size: fi.Size()}, {k: 8, m: 2, slice: 64 << 10, size: fi.Size()}, {k: 4, m: 3, slice: 256 << 10, size: fi.Size()}, {k: 16, m: 2, slice: 64 << 10, size: fi.Size()}} {
				if !g.valid() {
					t.Fatal(g)
				}
				var baseline [][32]byte
				var baseSums [][][32]byte
				var oldRead int64
				for rep := 0; rep < 3; rep++ {
					for _, variant := range []bool{rep%2 == 1, rep%2 == 0} {
						hs := make([]hash.Hash, g.k+g.m)
						sizes := make([]int64, len(hs))
						for j := range hs {
							hs[j] = sha256.New()
						}
						put := func(j int, off int64, p []byte) error {
							if off != sizes[j] {
								return fmt.Errorf("column ordering")
							}
							hs[j].Write(p)
							sizes[j] += int64(len(p))
							return nil
						}
						ctr := &prot225Counting{ReaderAt: f}
						runtime.GC()
						var before, after runtime.MemStats
						runtime.ReadMemStats(&before)
						at := time.Now()
						var st protEncodeStats
						var sums [][][32]byte

						if variant {
							sums, e = protEncode(ctr, info.id, g, &st, put, func(i int, off int64, p []byte) error { return put(g.k+i, off, p) })
						} else {
							sums, e = prot225StockEncode(ctr, info.id, g, &st, put, func(i int, off int64, p []byte) error { return put(g.k+i, off, p) })
						}
						wall := time.Since(at)
						runtime.ReadMemStats(&after)
						if e != nil {
							t.Fatal(e)
						}
						digests := make([][32]byte, len(hs))
						for j, h := range hs {
							if sizes[j] != g.colBytes(j) {
								t.Fatal("coverage", j)
							}
							digests[j] = [32]byte(h.Sum(nil))
						}
						if baseline == nil {
							baseline = digests
							baseSums = sums
							oldRead = st.ReadBytes
						} else if !reflect.DeepEqual(baseline, digests) || !reflect.DeepEqual(baseSums, sums) {
							t.Fatal("column bytes or slice digests disagree")
						}
						if variant {
							multi := mode != "nonrooted-mixed" && g.colBytes(0) > max(g.slice, protWindow/int64(g.m)/g.slice*g.slice)
							if multi && st.ReadBytes != g.size {
								t.Fatal("rooted non-single pass", st.ReadBytes, g.size)
							}
							if !multi && st.ReadBytes != oldRead {
								t.Fatal("control source reads changed", st.ReadBytes, oldRead)
							}
						}
						t.Logf("mode=%s k=%d m=%d slice=%d rep=%d stripe=%t wall=%s all_read=%d payload_read=%d allocations=%d", mode, g.k, g.m, g.slice, rep, variant, wall, ctr.n, st.ReadBytes, after.TotalAlloc-before.TotalAlloc)
					}
				}
			}
		})
	}
}

// Native persisted protection files, owned scratch store and ordinary
// configured local logical domains. Full recovery reads every logical byte
// using surviving column files, never the original pack.
func TestBacklogProt225PersistedSets(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_225_ROOT")
	corpus, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, cfg := range []struct {
		k, m, n int
		name    string
	}{{4, 2, 36 << 20, "mixed"}, {4, 3, 40 << 20, "dense"}} {
		t.Run(cfg.name, func(t *testing.T) {
			dir := t.TempDir()
			store := filepath.Join(dir, "store")
			s, e := OpenStore(store)
			if e != nil {
				t.Fatal(e)
			}
			b, e := s.newPackBuilderAs(tierHot, nil, 1000, true)
			if e != nil {
				t.Fatal(e)
			}
			rng := rand.New(rand.NewPCG(225, 17))
			for n := 0; n < cfg.n; {
				size := (5 + rng.IntN(71)) << 10
				if cfg.name == "dense" {
					size = (1 + rng.IntN(6)) << 10
				}
				size = min(size, cfg.n-n)
				q := make([]byte, size)
				if cfg.name == "mixed" {
					copy(q, corpus[n:n+size])
				} else {
					for i := range q {
						q[i] = byte(rng.Uint32())
					}
				}
				b.Add(sha256.Sum256(q), q)
				n += size
			}
			path, entries, e := b.Finish()
			if e != nil {
				t.Fatal(e)
			}
			info, e := s.publishPack(tierHot, path, entries)
			if e != nil {
				t.Fatal(e)
			}
			b.Abort()
			path = info.path
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			n, e := io.Copy(h, f)
			if e != nil {
				t.Fatal(e)
			}
			expected := h.Sum(nil)
			g := protGeom{k: cfg.k, m: cfg.m, slice: protDefaultSlice, size: n}
			if !g.valid() || g.colBytes(0) <= max(g.slice, protWindow/int64(g.m)/g.slice*g.slice) {
				t.Fatal("need genuine multiwindow", g)
			}
			// Independent stock byte/slice oracle even for real native published files.
			hs := make([]hash.Hash, g.k+g.m)
			for j := range hs {
				hs[j] = sha256.New()
			}
			var oldStats protEncodeStats
			put := func(j int, _ int64, q []byte) error { hs[j].Write(q); return nil }
			sums, e := prot225StockEncode(f, info.id, g, &oldStats, put, func(i int, off int64, q []byte) error { return put(g.k+i, off, q) })
			if e != nil {
				t.Fatal(e)
			}
			f.Close()
			domains := make([]string, g.k+g.m)
			for j := range domains {
				domains[j] = filepath.Join(dir, fmt.Sprintf("domain-%02d", j))
				if e = os.MkdirAll(domains[j], 0755); e != nil {
					t.Fatal(e)
				}
			}
			lock, e := acquireStoreLock(store, true)
			if e != nil {
				t.Fatal(e)
			}
			if e = protectInit(store, protInitOptions{K: g.k, M: g.m, Domains: domains, SharedDevice: true}); e != nil {
				lock.release()
				t.Fatal(e)
			}
			config, e := readProtectConfig(store)
			if e != nil {
				lock.release()
				t.Fatal(e)
			}
			places, e := openProtPlaces(store, config, true)
			if e != nil {
				lock.release()
				t.Fatal(e)
			}
			var st protEncodeStats
			touched := map[int]bool{}
			if e = protEncodePack(path, info.id, g, false, places, &protSet{id: info.id, k: g.k, m: g.m, slice: g.slice}, nil, &st, touched); e != nil {
				places.close()
				lock.release()
				t.Fatal(e)
			}
			for j := range touched {
				if e = syncDir(places.all[j].dir); e != nil {
					places.close()
					lock.release()
					t.Fatal(e)
				}
			}
			sets, e := scanProtSets(places)
			if e != nil {
				places.close()
				lock.release()
				t.Fatal(e)
			}
			if len(sets[info.id]) != 1 || !sets[info.id][0].complete(g, places, false) {
				places.close()
				lock.release()
				t.Fatal("incomplete native set")
			}
			// Every persisted metadata slice digest matches the independent stock oracle.
			ps := sets[info.id][0]
			complete, e := openProtSet(ps, places, "")
			if e != nil {
				places.close()
				lock.release()
				t.Fatal(e)
			}
			if !reflect.DeepEqual(complete.sums, sums) {
				complete.close()
				places.close()
				lock.release()
				t.Fatal("persisted slice proof")
			}
			complete.close()

			places.close()
			lock.release()
			if st.ReadBytes != n {
				t.Fatal("native persisted source reread", st.ReadBytes, n)
			}
			t.Logf("native family=%s pack=%d k=%d m=%d stock_read=%d native_read=%d", cfg.name, n, g.k, g.m, oldStats.ReadBytes, st.ReadBytes)
			// The original path is not used by the reader. Test every exactly-missing
			// pair for both geometries; m=3 additionally tests three omitted columns.
			for a := 0; a < g.k+g.m; a++ {
				for z := a + 1; z < g.k+g.m; z++ {
					t.Run(fmt.Sprintf("missing-%d-%d", a, z), func(t *testing.T) {
						for _, j := range []int{a, z} {
							if e = os.Rename(domains[j], domains[j]+".absent"); e != nil {
								t.Fatal(e)
							}
							defer os.Rename(domains[j]+".absent", domains[j])
						}
						p, e := openProtPlaces(store, config, false)
						if e != nil {
							t.Fatal(e)
						}
						defer p.close()
						sets, e := scanProtSets(p)
						if e != nil || len(sets[info.id]) != 1 {
							t.Fatal(e)
						}
						r, e := openProtSet(sets[info.id][0], p, "")
						if e != nil {
							t.Fatal(e)
						}
						defer r.close()
						out := sha256.New()
						size, e := io.Copy(out, io.NewSectionReader(r, 0, n))
						if e != nil || size != n || !bytes.Equal(out.Sum(nil), expected) {
							t.Fatal("exact reconstructed pack", size, e)
						}
					})
				}
			}
			if cfg.m == 3 {
				for _, j := range []int{0, 2, 5} {
					if e = os.Rename(domains[j], domains[j]+".absent"); e != nil {
						t.Fatal(e)
					}
					defer os.Rename(domains[j]+".absent", domains[j])
				}
				p, e := openProtPlaces(store, config, false)
				if e != nil {
					t.Fatal(e)
				}
				defer p.close()
				sets, e := scanProtSets(p)
				if e != nil || len(sets[info.id]) != 1 {
					t.Fatal(e)
				}
				r, e := openProtSet(sets[info.id][0], p, "")
				if e != nil {
					t.Fatal(e)
				}
				defer r.close()
				out := sha256.New()
				size, e := io.Copy(out, io.NewSectionReader(r, 0, n))
				if e != nil || size != n || !bytes.Equal(out.Sum(nil), expected) {
					t.Fatal("three-column exact recovery", size, e)
				}
			}
		})
	}
}
