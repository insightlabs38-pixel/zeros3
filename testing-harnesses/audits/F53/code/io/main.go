// f53io: what this host's storage stack does for the read shapes ZeroS3's scans use.
// Owned scratch file only. Cold = the file's clean pages dropped with posix_fadvise(DONTNEED) (no global cache drop).
// Each cell reports wall MB/s, device sectors read (/sys/block/<dev>/stat), page-cache growth (/proc/meminfo Cached).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func devStat(dev string) (reads, sectors int64) {
	b, _ := os.ReadFile("/sys/block/" + dev + "/stat")
	f := strings.Fields(string(b))
	reads, _ = strconv.ParseInt(f[0], 10, 64)
	sectors, _ = strconv.ParseInt(f[2], 10, 64)
	return
}

func cachedKB() int64 {
	b, _ := os.ReadFile("/proc/meminfo")
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "Cached:") {
			v, _ := strconv.ParseInt(strings.Fields(l)[1], 10, 64)
			return v
		}
	}
	return 0
}

func dropFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0) // POSIX_FADV_DONTNEED
}

// aligned returns n bytes whose start is a multiple of 4096 (Go's large allocations are page aligned in practice;
// checked by a trial read: O_DIRECT refuses a misaligned buffer with EINVAL).
func aligned(n int) []byte { return make([]byte, n) }

type cell struct {
	Mode      string  `json:"mode"`
	Req       int     `json:"req_kib"`
	QD        int     `json:"qd"`
	Cold      bool    `json:"cold"`
	MBps      float64 `json:"mb_per_s"`
	DevMB     float64 `json:"device_mb_read"`
	DevReqs   int64   `json:"device_read_requests"`
	CachedMB  float64 `json:"page_cache_growth_mb"`
	CPUms     float64 `json:"cpu_ms"`
	Err       string  `json:"err,omitempty"`
}

func cpu() float64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return float64(r.Utime.Nano()+r.Stime.Nano()) / 1e6
}

func run(path, dev string, direct bool, req, qd int, cold bool, size int64) cell {
	c := cell{Mode: map[bool]string{false: "buffered", true: "direct"}[direct], Req: req >> 10, QD: qd, Cold: cold}
	if cold {
		dropFile(path)
	}
	flags := os.O_RDONLY
	if direct {
		flags |= syscall.O_DIRECT
	}
	f, err := os.OpenFile(path, flags, 0)
	if err != nil {
		c.Err = err.Error()
		return c
	}
	defer f.Close()
	r0, s0 := devStat(dev)
	k0, u0 := cachedKB(), cpu()
	t := time.Now()
	// qd workers take consecutive requests from a shared cursor (sequential overall, qd in flight).
	var mu sync.Mutex
	var next int64
	var wg sync.WaitGroup
	var firstErr error
	for range qd {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b := aligned(req)
			for {
				mu.Lock()
				off := next
				next += int64(req)
				mu.Unlock()
				if off >= size {
					return
				}
				if _, err := f.ReadAt(b, off); err != nil && err.Error() != "EOF" {
					mu.Lock()
					if firstErr == nil {
						firstErr = err
					}
					mu.Unlock()
					return
				}
			}
		}()
	}
	wg.Wait()
	el := time.Since(t).Seconds()
	r1, s1 := devStat(dev)
	c.MBps = float64(size) / el / 1e6
	c.DevMB, c.DevReqs = float64(s1-s0)*512/1e6, r1-r0
	c.CachedMB = float64(cachedKB()-k0) / 1e3
	c.CPUms = cpu() - u0
	if firstErr != nil {
		c.Err = firstErr.Error()
	}
	return c
}

func main() {
	path := flag.String("file", "", "scratch file (created)")
	dev := flag.String("dev", "vda", "block device under the file")
	mib := flag.Int64("mib", 2048, "file MiB")
	reps := flag.Int("reps", 2, "repetitions of the matrix")
	flag.Parse()
	size := *mib << 20
	if st, err := os.Stat(*path); err != nil || st.Size() != size {
		f, err := os.Create(*path)
		if err != nil {
			panic(err)
		}
		b := make([]byte, 4<<20)
		for i := range b {
			b[i] = byte(i*7 + i>>9)
		}
		for off := int64(0); off < size; off += int64(len(b)) {
			b[0] = byte(off >> 22)
			f.Write(b)
		}
		t := time.Now()
		f.Sync()
		fmt.Fprintf(os.Stderr, "fsync of %d MiB: %v\n", *mib, time.Since(t))
		f.Close()
	}
	enc := json.NewEncoder(os.Stdout)
	for range *reps {
		for _, x := range []struct {
			direct  bool
			req, qd int
			cold    bool
		}{
			{false, 256 << 10, 1, true}, {false, 1 << 20, 1, true}, {false, 256 << 10, 4, true},
			{true, 256 << 10, 1, true}, {true, 1 << 20, 1, true}, {true, 4 << 20, 1, true}, {true, 256 << 10, 4, true}, {true, 1 << 20, 4, true},
			{false, 256 << 10, 1, false}, // warm: file fully cached by the previous buffered pass
			{true, 1 << 20, 4, false},    // direct over a warm file: still reads the device
		} {
			if !x.cold {
				run(*path, *dev, false, 1<<20, 1, false, size) // make it warm
			}
			enc.Encode(run(*path, *dev, x.direct, x.req, x.qd, x.cold, size))
		}
	}
}
