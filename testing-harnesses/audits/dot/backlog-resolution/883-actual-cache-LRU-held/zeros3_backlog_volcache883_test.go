package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var backlogVolLRU883 atomic.Bool

func cpu883() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func clear883(s *Store, mode int) {
	c := &s.vols.cache
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cur, c.old, c.lru = nil, nil, nil
	c.head, c.tail = nil, nil
	c.bytes = 0
	c.testHits, c.testMiss = 0, 0
	backlogVolLRU883.Store(mode == 1)
}
func TestBacklogVolCacheActual883(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_883_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "elf116-corpus", "rg-14.1.1.elf"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	const count = 32768
	name := func(i int) string { return fmt.Sprintf("g%03d-%04d", i/128, i%128) }
	data := make([][]byte, count)
	w, e := s.fileTreeNew()
	must(e)
	for i := 0; i < count; i++ {
		at := (i * 8191) % (len(raw) - 256)
		data[i] = raw[at : at+256]
		f, e := w.OpenFile(name(i), os.O_RDWR|os.O_CREATE, 0644)
		must(e)
		n, e := f.WriteAt(data[i], 0)
		must(e)
		if n != len(data[i]) {
			t.Fatal("fixture write length")
		}
		must(f.Close())
	}
	r, e := w.Commit()
	must(e)
	must(w.Close())
	roots := []*FileTreeRoot{r}
	expected := [][][]byte{append([][]byte(nil), data...)}
	for gen := 1; gen <= 3; gen++ {
		w, e := s.FileTreeOpen(r.Tree, r.Gen)
		must(e)
		for j := 0; j < 4096; j++ {
			i := (gen*641 + j) % count
			at := (i*19391 + gen*130007) % (len(raw) - 2048)
			data[i] = raw[at : at+2048]
			f, e := w.OpenFile(name(i), os.O_RDWR|os.O_CREATE, 0644)
			must(e)
			n, e := f.WriteAt(data[i], 0)
			must(e)
			if n != len(data[i]) {
				t.Fatal("fixture write length")
			}
			must(f.Close())
		}
		r, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, r)
		expected = append(expected, append([][]byte(nil), data...))
	}
	for i, r := range roots {
		t.Logf("treecache883 native generation=%d levels=%d runs=%d files=%d", i, r.tree.level, len(r.runs), r.Counts.Files)
	}
	volumeSource, e := os.ReadFile(filepath.Join(root, "ingest84", "corpus", "real-cldr-crd-concat"))
	must(e)
	volumeSource = volumeSource[:32<<20]
	vr, e := s.VolumeImport(bytes.NewReader(volumeSource), int64(len(volumeSource)), VolumeGeometry{Block: 4096})
	must(e)
	for _, kind := range []string{"stable", "uniform", "mixed"} {
		for _, workers := range []int{1, 8} {
			for rep := 0; rep < 3; rep++ {
				for arm := 0; arm < 2; arm++ {
					mode := (rep + arm) % 2
					clear883(s, mode)
					runtime.GC()
					var before, after runtime.MemStats
					runtime.ReadMemStats(&before)
					start, cpu := time.Now(), cpu883()
					var bad atomic.Int64
					for g, r := range roots {
						var wg sync.WaitGroup
						for worker := 0; worker < workers; worker++ {
							wg.Add(1)
							go func(worker int) {
								defer wg.Done()
								rng := rand.New(rand.NewSource(883 + int64(g*13+worker)))
								cur, e := s.FileTreeOpenReader(r.Tree, r.Gen)
								if e != nil {
									bad.Add(1)
									return
								}
								defer cur.Close()
								var prev *FileTreeReader
								if g > 0 {
									prev, e = s.FileTreeOpenReader(roots[g-1].Tree, roots[g-1].Gen)
									if e != nil {
										bad.Add(1)
										return
									}
									defer prev.Close()
								}
								var vol *VolumeReader
								if kind == "mixed" {
									vol, e = s.VolumeOpenReader(vr.Volume, vr.Gen)
									if e != nil {
										bad.Add(1)
										return
									}
									defer vol.Close()
								}
								buf := make([]byte, 4096)
								for seq := worker; seq < 4000; seq += workers {
									if vol != nil && seq%5 == 0 {
										off := int64(rng.Intn(len(volumeSource)/4096) * 4096)
										n, e := vol.ReadAt(buf, off)
										if n != 4096 || e != nil && e != io.EOF || !bytes.Equal(buf, volumeSource[off:off+4096]) {
											bad.Add(1)
											return
										}
										continue
									}
									var i int
									if kind == "uniform" {
										i = rng.Intn(count)
									} else if seq%10 < 8 {
										i = 3*128 + rng.Intn(128)
									} else {
										i = rng.Intn(count)
									}
									rr, gg := cur, g
									if prev != nil && seq%5 == 0 {
										rr, gg = prev, g-1
									}
									f, e := rr.Open(name(i))
									if e != nil {
										bad.Add(1)
										return
									}
									want := expected[gg][i]
									got := buf[:len(want)]
									n, e := f.ReadAt(got, 0)
									if n != len(want) || e != nil && e != io.EOF || !bytes.Equal(got, want) {
										bad.Add(1)
										return
									}
								}
							}(worker)
						}
						wg.Wait()
						if bad.Load() != 0 {
							t.Fatal("native exact workload", kind, g, workers, mode, bad.Load())
						}
					}
					wall, used := time.Since(start), cpu883()-cpu
					runtime.ReadMemStats(&after)
					cache := &s.vols.cache
					cache.mu.Lock()
					hits, miss, charge := cache.testHits, cache.testMiss, cache.bytes
					entries := len(cache.cur) + len(cache.old) + len(cache.lru)
					cache.mu.Unlock()
					runtime.GC()
					var live runtime.MemStats
					runtime.ReadMemStats(&live)
					t.Logf("actualcache883 kind=%s workers=%d rep=%d mode=%d hits=%d miss=%d entries=%d current_charge=%d alloc=%d heap=%d cpu=%s wall=%s", kind, workers, rep, mode, hits, miss, entries, charge, after.TotalAlloc-before.TotalAlloc, live.HeapAlloc, used, wall)
				}
			}
		}
	}
	clear883(s, 0)
	// Check all final files and deep all retained native roots outside the measured trace.
	r = roots[len(roots)-1]
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	must(e)
	for i, w := range expected[len(expected)-1] {
		f, e := rd.Open(name(i))
		must(e)
		got := make([]byte, len(w))
		n, e := f.ReadAt(got, 0)
		if n != len(w) || e != nil && e != io.EOF || !bytes.Equal(w, got) {
			t.Fatal("exact complete final file", i, e)
		}
	}
	must(rd.Close())
	vread, e := s.VolumeOpenReader(vr.Volume, vr.Gen)
	must(e)
	vbuf := make([]byte, 1<<20)
	for off := 0; off < len(volumeSource); off += len(vbuf) {
		n := min(len(vbuf), len(volumeSource)-off)
		nr, e := vread.ReadAt(vbuf[:n], int64(off))
		if nr != n || e != nil && e != io.EOF || !bytes.Equal(vbuf[:n], volumeSource[off:off+n]) {
			t.Fatal("exact whole native volume", off, e)
		}
	}
	must(vread.Close())
	deep, e := s.Verify(true)
	if e != nil || !deep.OK() {
		t.Fatal("native deep", e, deep.Issues)
	}
}
