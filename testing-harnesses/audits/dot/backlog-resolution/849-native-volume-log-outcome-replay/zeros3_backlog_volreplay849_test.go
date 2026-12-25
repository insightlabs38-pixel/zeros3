package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu849() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func replay849(source *Store, base *VolumeRoot, w *VolumeWriter, coalesce bool) (writes int, eligible bool, err error) {
	stock := func() (int, error) {
		n := 0
		_, _, e := source.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, func(r *volLogRec) error { n += len(r.blocks); return r.apply(w) })
		return n, e
	}
	if !coalesce {
		n, e := stock()
		return n, false, e
	}
	// Native stock reader validates every record including all bytes/CRC and
	// ordering first. No working state changed before capability proven.
	latest := map[uint64][]byte{}
	var first []uint64
	eligible = true
	bs := base.geo.block()
	_, _, err = source.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, func(r *volLogRec) error {
		if !eligible {
			return nil
		}
		if len(r.rows) != 0 || r.size != base.Size {
			eligible = false
			return nil
		}
		for i, b := range r.blocks {
			if _, ok := latest[b]; !ok {
				first = append(first, b)
				// Constrained geometry: keep below ordinary checkpoint/stage pressure.
				if int64(len(first))*bs > 4<<20 {
					eligible = false
					return nil
				}
			}
			// The native stock scanner retains its own immutable file-read bytes;
			// these slices are used only before this reference returns.
			latest[b] = r.data[int64(i)*bs : int64(i+1)*bs]
		}
		return nil
	})
	if err != nil {
		return 0, false, err
	}
	if !eligible {
		n, e := stock()
		return n, false, e
	}
	for _, b := range first {
		if _, err = w.WriteAt(latest[b], int64(b)*bs); err != nil {
			return writes, true, err
		}
		writes++
	}
	return writes, true, nil
}
func map849(a, b *VolumeRoot) bool {
	return a.Volume == b.Volume && a.Gen == b.Gen && a.Size == b.Size && a.Parent == b.Parent && a.tree == b.tree && a.Data == b.Data && a.Zero == b.Zero && reflect.DeepEqual(a.runs, b.runs) && reflect.DeepEqual(a.rows, b.rows)
}
func TestBacklogVolReplay849(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_849_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 4<<20 {
		t.Fatal(e)
	}
	for _, arm := range [][3]int{{4096, 512, 16}, {65536, 512, 16}, {4096, 512, 512}, {65536, 64, 64}, {4096, 128, 0}} {
		geom, count, working := arm[0], arm[1], arm[2]
		t.Run(fmt.Sprint(arm), func(t *testing.T) {
			dir := t.TempDir()
			baseDir := filepath.Join(dir, "base")
			s, e := OpenStore(baseDir)
			if e != nil {
				t.Fatal(e)
			}
			base, e := s.VolumeCreate(8<<20, VolumeGeometry{Block: geom})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			prodDir := filepath.Join(dir, "producer")
			if e = os.CopyFS(prodDir, os.DirFS(baseDir)); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(prodDir)
			if e != nil {
				t.Fatal(e)
			}
			d, e := s.VolumeOpenSession(base.Volume, base.Gen, [16]byte{85})
			if e != nil {
				t.Fatal(e)
			}
			expected := make([]byte, 8<<20)
			for i := 0; i < count; i++ {
				at := (i * 9371) % (len(raw) - geom)
				off := (i % max(working, 16)) * geom
				if working == 0 && i%7 == 0 {
					clear(expected[off : off+geom])
					if e = d.WriteZeroes(int64(off), int64(geom)); e != nil {
						t.Fatal(e)
					}
				} else {
					copy(expected[off:off+geom], raw[at:at+geom])
					if n, e := d.WriteAt(raw[at:at+geom], int64(off)); e != nil || n != geom {
						t.Fatal(e, n)
					}
				}
				if e = d.Flush(); e != nil {
					t.Fatal(e)
				}
			}
			h, info, e := s.volLogScan(base.Volume, base.Gen, base.Parent, base.geo, nil)
			if e != nil || h == nil || info.Records != count {
				t.Fatal("actual native single log", e, info)
			}
			var oracle *VolumeRoot
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					dst := filepath.Join(dir, fmt.Sprintf("dest-%d-%d", rep, mode))
					if e = os.CopyFS(dst, os.DirFS(baseDir)); e != nil {
						t.Fatal(e)
					}
					q, e := OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					w, e := q.VolumeOpenWriter(base.Volume, base.Gen)
					if e != nil {
						t.Fatal(e)
					}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := cpu849()
					writes, eligible, e := replay849(s, base, w, mode == 1)
					if e != nil {
						t.Fatal(e)
					}
					replayWall, replayCPU := time.Since(start), cpu849()-cpu
					r, e := w.Commit()
					if e != nil {
						t.Fatal(e)
					}
					w.Close()
					totalWall, totalCPU := time.Since(start), cpu849()-cpu
					runtime.ReadMemStats(&b)
					if oracle == nil {
						oracle = r
					} else if !map849(oracle, r) {
						t.Fatal("exact physical map references/accounting changed")
					}
					if e = q.Close(); e != nil {
						t.Fatal(e)
					}
					q, e = OpenStore(dst)
					if e != nil {
						t.Fatal(e)
					}
					value, got, e := q.VolumeDigest(r.Volume, r.Gen)
					if e != nil || value != sha256.Sum256(expected) || got.Commitment() != r.Commitment() {
						t.Fatal("exact whole native result", e)
					}
					if v, e := q.Verify(true); e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
					if e = q.Close(); e != nil {
						t.Fatal(e)
					}
					if e = os.RemoveAll(dst); e != nil {
						t.Fatal(e)
					}
					t.Logf("replay849 geom=%d records=%d working=%d rep=%d mode=%d eligible=%t writes=%d log_bytes=%d alloc=%d replay_cpu=%s replay_wall=%s total_cpu=%s total_wall=%s", geom, count, working, rep, mode, eligible, writes, info.Bytes, b.TotalAlloc-a.TotalAlloc, replayCPU, replayWall, totalCPU, totalWall)
				}
			}
			target, _, e := d.Publish()
			if e != nil {
				t.Fatal(e)
			}
			if e = d.Close(); e != nil {
				t.Fatal(e)
			}
			value, _, e := s.VolumeDigest(target.Volume, target.Gen)
			if e != nil || value != sha256.Sum256(expected) {
				t.Fatal("complete source native result", e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
		})
	}
}
