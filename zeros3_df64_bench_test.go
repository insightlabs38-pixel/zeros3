package main

// DF64: local packed-record reads from a resolved location to verified bytes.
// go test -run '^$' -bench DF64Read -benchtime 20000x . (ZEROS3_DF64_FIX=raw1k,txt16k,... selects fixtures)

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type df64Fix struct {
	s    *Store
	st   *packState
	sums [][32]byte
	locs []packLoc
	keys []string
	size int
}

var df64Fixes sync.Map // name -> *df64Fix

// df64Text is compressible, varied text (DEFLATE keeps it).
func df64Text(seed uint64, n int) []byte {
	r := rand.New(rand.NewPCG(seed, 64))
	words := strings.Fields("the of and to in is for on with as by at from that this be are or an it was which pack record read index chunk store object range byte verify digest")
	var b bytes.Buffer
	for b.Len() < n {
		b.WriteString(words[r.IntN(len(words))])
		if r.IntN(9) == 0 {
			b.WriteString(strconv.Itoa(r.IntN(100000)))
		}
		b.WriteByte(" \n"[r.IntN(12)/11])
	}
	return b.Bytes()[:n]
}

// df64Fixture builds (once per process) a store of n objects of size bytes,
// repacked (compressed where it pays), and resolves every chunk's primary copy.
func df64Fixture(b testing.TB, name string) *df64Fix {
	if v, ok := df64Fixes.Load(name); ok {
		return v.(*df64Fix)
	}
	kind := name[:strings.IndexAny(name, "0123456789")]
	size, _ := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(name, kind), "k"))
	size <<= 10
	n := max(64, min(8192, (48<<20)/size))
	if v, err := strconv.Atoi(os.Getenv("ZEROS3_DF64_OBJS")); err == nil && v > 0 {
		n = v
	}
	dir, err := os.MkdirTemp("", "df64-"+name+"-")
	if err != nil {
		b.Fatal(err)
	}
	s, err := OpenStore(dir)
	mustOKTB(b, err)
	mustOKTB(b, s.CreateBucket("b"))
	keys := make([]string, n)
	for i := range n {
		var body []byte
		if kind == "txt" || kind == "blk" {
			body = df64Text(uint64(i), size)
		} else {
			body = p1cBody(i, size)
		}
		keys[i] = fmt.Sprintf("o/%06d", i)
		_, err := s.PutObject("b", keys[i], body, "application/octet-stream", nil)
		mustOKTB(b, err)
	}
	mustOKTB(b, s.Close())
	if os.Getenv("ZEROS3_DF64_NOREPACK") == "" {
		var blockLog uint8
		if strings.HasPrefix(kind, "blk") { // restartable DEFLATE records of 16 KiB blocks: span reads
			blockLog = 14
		}
		_, err = repackStore(dir, repackOptions{TargetBytes: 64 << 20, MaxLivePercent: 100, Compress: true, Recompress: true, BlockLog: blockLog})
		mustOKTB(b, err)
	}
	s, err = OpenStore(dir)
	mustOKTB(b, err)
	f := &df64Fix{s: s, st: s.packSnap(), keys: keys, size: size}
	for _, k := range keys {
		_, man, err := s.HeadObject("b", k)
		mustOKTB(b, err)
		for _, c := range man.Chunks {
			var sum [32]byte
			hex.Decode(sum[:], []byte(c.SHA256))
			loc, ok := packPrimary(s, f.st, nil, sum, c.Length)
			if !ok {
				b.Fatalf("%s: chunk not packed", k)
			}
			f.sums, f.locs = append(f.sums, sum), append(f.locs, loc)
		}
	}
	codecs := map[byte]int{}
	for _, l := range f.locs {
		codecs[l.codec]++
	}
	b.Logf("fixture %s: %d objects, %d records, %d packs, codecs %v, dir %s", name, n, len(f.sums), len(f.st.packs), codecs, dir)
	df64Fixes.Store(name, f)
	return f
}

// df64IO reads this process's read syscalls (syscr) from /proc/self/io.
func df64IO() int64 {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, "syscr: "); ok {
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
	}
	return 0
}

func BenchmarkDF64Read(b *testing.B) {
	fixes := "raw1k,raw16k,txt16k,raw64k,txt64k"
	if v := os.Getenv("ZEROS3_DF64_FIX"); v != "" {
		fixes = v
	}
	b.Setenv("ZEROS3_CHUNK_CACHE_MIB", "0")
	for _, name := range strings.Split(fixes, ",") {
		f := df64Fixture(b, name)
		f.s.ccache = nil
		order := rand.New(rand.NewPCG(1, 2)).Perm(len(f.sums))
		recLen := func(k int) int { return int(f.locs[k].logical) }
		lane := func(lane string, want func(int) int, read func(k int) ([]byte, error)) {
			b.Run(name+"/"+lane, func(b *testing.B) {
				b.ReportAllocs()
				io0, op0 := df64IO(), packOpens.Load()
				var bytes int64
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					k := order[i%len(order)]
					data, err := read(k)
					if err != nil || len(data) != want(k) {
						b.Fatal(err)
					}
					bytes += int64(len(data))
				}
				b.StopTimer()
				b.SetBytes(bytes / int64(b.N))
				b.ReportMetric(float64(df64IO()-io0)/float64(b.N), "syscr/op")
				b.ReportMetric(float64(packOpens.Load()-op0)/float64(b.N), "opens/op")
			})
		}
		lane("casRead", recLen, func(k int) ([]byte, error) { return f.s.casRead(f.sums[k]) })
		h := &packHandles{fds: &f.s.fds}
		lane("fdHandle", recLen, func(k int) ([]byte, error) {
			d, err := f.st.readPackedT(f.sums[k], f.locs[k], h, nil)
			h.close()
			return d, err
		})
		pr := newPackRunReader(f.st, nil, &f.s.fds)
		lane("run1", recLen, func(k int) ([]byte, error) {
			out, errs := pr.read(f.sums[k:k+1], f.locs[k:k+1])
			return out[0], errs[0]
		})
		pr.close()
		hold := os.Getenv("ZEROS3_DF64_HOLD") != ""
		b.Run(name+"/run1par", func(b *testing.B) {
			b.ReportAllocs()
			var next atomic.Int64
			b.RunParallel(func(pb *testing.PB) {
				pr := newPackRunReader(f.st, nil, &f.s.fds)
				defer pr.close()
				for pb.Next() {
					k := order[int(next.Add(1))%len(order)]
					out, errs := pr.read(f.sums[k:k+1], f.locs[k:k+1])
					if errs[0] != nil || len(out[0]) != recLen(k) {
						b.Error(errs[0])
						return
					}
					if !hold {
						pr.close() // a request ends: its descriptor goes back to the cache
					}
				}
			})
		})
		b.Run(name+"/getObjectPar", func(b *testing.B) {
			b.ReportAllocs()
			var next atomic.Int64
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					k := f.keys[int(next.Add(1)*7919)%len(f.keys)]
					if _, d, err := f.s.GetObject("b", k); err != nil || len(d) != f.size {
						b.Error(err)
						return
					}
				}
			})
		})
		b.Run(name+"/casReadPar", func(b *testing.B) {
			b.ReportAllocs()
			var next atomic.Int64
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					k := order[int(next.Add(1))%len(order)]
					if d, err := f.s.casRead(f.sums[k]); err != nil || len(d) != recLen(k) {
						b.Error(err)
						return
					}
				}
			})
		})
		var spans []int // records a 4 KiB range reads in part
		for k, l := range f.locs {
			if f.st.spanReadable(l) && l.logical >= 8192 {
				spans = append(spans, k)
			}
		}
		if len(spans) > 0 {
			lane("span4k", func(int) int { return 4096 }, func(i int) ([]byte, error) {
				k := spans[i%len(spans)]
				off := min(int64(i*4096)%int64(recLen(k)), int64(recLen(k))-4096)
				d, at, whole, err := f.s.casReadSpan(f.sums[k], int64(recLen(k)), off, 4096, nil)
				if err == nil && whole {
					return nil, fmt.Errorf("span of %x read whole", f.sums[k])
				}
				if err == nil {
					d = d[off-at : off-at+4096]
				}
				return d, err
			})
		}
		if f.size <= 64<<10 {
			objs := rand.New(rand.NewPCG(3, 4)).Perm(len(f.keys))
			lane("getObject", func(int) int { return f.size }, func(k int) ([]byte, error) {
				_, d, err := f.s.GetObject("b", f.keys[objs[k%len(objs)]])
				return d, err
			})
		}
	}
}

// df64ProcIO returns a field of /proc/self/io (read_bytes is block-device traffic).
func df64ProcIO(field string) int64 {
	b, _ := os.ReadFile("/proc/self/io")
	for _, l := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(l, field+": "); ok {
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
	}
	return 0
}

// df64Evict drops the fixture's pack files from the page cache (POSIX_FADV_DONTNEED on
// this process's own files; no system-wide flush).
func df64Evict(t testing.TB, f *df64Fix) {
	for _, p := range f.st.packs {
		fd, err := syscall.Open(p.path, syscall.O_RDONLY, 0)
		mustOKTB(t, err)
		syscall.Syscall6(syscall.SYS_FADVISE64, uintptr(fd), 0, 0, 4 /* DONTNEED */, 0, 0)
		syscall.Close(fd)
	}
}

// TestDF64Cold: ZEROS3_DF64_COLD=raw1k,... reads records after evicting the packs and
// reports device bytes (read_bytes) against logical and requested bytes.
func TestDF64Cold(t *testing.T) {
	fixes := os.Getenv("ZEROS3_DF64_COLD")
	if fixes == "" {
		t.Skip("set ZEROS3_DF64_COLD")
	}
	n := 2000
	fmt.Sscan(os.Getenv("ZEROS3_DF64_N"), &n)
	for _, name := range strings.Split(fixes, ",") {
		f := df64Fixture(t, name)
		for _, mode := range []string{"random", "sequential"} {
			idx := rand.New(rand.NewPCG(5, 6)).Perm(len(f.sums))[:min(n, len(f.sums))]
			if mode == "sequential" {
				slices.Sort(idx)
			}
			df64Evict(t, f)
			pr := newPackRunReader(f.st, nil, &f.s.fds)
			io0, rb0 := df64ProcIO("syscr"), df64ProcIO("read_bytes")
			var logical, stored int64
			lat := make([]time.Duration, 0, len(idx))
			t0 := time.Now()
			for _, k := range idx {
				t1 := time.Now()
				out, errs := pr.read(f.sums[k:k+1], f.locs[k:k+1])
				lat = append(lat, time.Since(t1))
				if errs[0] != nil || len(out[0]) != int(f.locs[k].logical) {
					t.Fatal(errs[0])
				}
				logical += int64(f.locs[k].logical)
				stored += int64(f.locs[k].stored) + f.st.locEntry(f.sums[k], f.locs[k]).recHdr()
			}
			wall := time.Since(t0)
			pr.close()
			slices.Sort(lat)
			t.Logf("%s %s: %d reads, wall %v (%.1f us/read, p50 %v p99 %v), syscr %d, requested %d B, logical %d B, device %d B (%.2fx requested)",
				name, mode, len(idx), wall.Round(time.Millisecond), float64(wall.Microseconds())/float64(len(idx)), lat[len(lat)/2], lat[len(lat)*99/100],
				df64ProcIO("syscr")-io0, stored, logical, df64ProcIO("read_bytes")-rb0, float64(df64ProcIO("read_bytes")-rb0)/float64(stored))
		}
	}
}
