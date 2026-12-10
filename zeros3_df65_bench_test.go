package main

// DF65 pack staging and publication workloads, shared by A/B binaries.
// cpu-ns/op is process CPU (all goroutines, user+sys) per operation; bodies
// and records are generated outside timing.
//
//	go test -run '^$' -bench 'DF65' -benchmem

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// df65Records returns n records of about size bytes each (sizes vary by
// +-25%), with their digests.
func df65Records(seed uint64, n, size int) ([][32]byte, [][]byte) {
	sums, data := make([][32]byte, n), make([][]byte, n)
	for i := range n {
		sz := size*3/4 + int((uint64(i)*2654435761+seed)%uint64(size/2+1))
		data[i] = df57Body(seed<<20|uint64(i), sz)
		sums[i] = sha256.Sum256(data[i])
	}
	return sums, data
}

// BenchmarkDF65Publish: one hot raw pack staged from prepared records,
// finished and published (verified readback, rename, directory sync,
// locator) with c concurrent publishers. No CDC or chunk hashing is timed.
func BenchmarkDF65Publish(b *testing.B) {
	for _, shape := range []struct{ packBytes, recBytes int }{{1 << 20, 16 << 10}, {4 << 20, 64 << 10}, {16 << 20, 64 << 10}, {64 << 20, 128 << 10}} {
		n := shape.packBytes / shape.recBytes
		for _, clients := range []int{1, 4} {
			b.Run(fmt.Sprintf("%dMiB/%dKiB/c%d", shape.packBytes>>20, shape.recBytes>>10, clients), func(b *testing.B) {
				store, err := OpenStore(b.TempDir())
				if err != nil {
					b.Fatal(err)
				}
				defer store.Close()
				type set struct {
					sums [][32]byte
					data [][]byte
				}
				sets := make([]set, clients)
				for c := range sets {
					sets[c].sums, sets[c].data = df65Records(uint64(shape.packBytes)|uint64(c)<<40|0x65, n, shape.recBytes)
				}
				var next atomic.Int64
				b.SetBytes(int64(shape.packBytes))
				b.ReportAllocs()
				done := make(chan struct{})
				b.ResetTimer()
				c0 := df59CPU()
				for c := range clients {
					go func() {
						defer func() { done <- struct{}{} }()
						st := sets[c]
						for {
							k := next.Add(1)
							if k > int64(b.N) {
								return
							}
							// a distinct first record makes every pack distinct
							binary.LittleEndian.PutUint64(st.data[0], uint64(k))
							st.sums[0] = sha256.Sum256(st.data[0])
							pb, err := store.newPackBuilder(tierHot, nil, n)
							if err != nil {
								b.Error(err)
								return
							}
							for i := range st.data {
								pb.Add(st.sums[i], st.data[i])
							}
							path, entries, err := pb.Finish()
							if err == nil {
								_, err = store.publishPackExact(tierHot, path, entries, &pb.sum)
							}
							if err != nil {
								b.Error(err)
								return
							}
						}
					}()
				}
				for range clients {
					<-done
				}
				b.ReportMetric(float64(df59CPU()-c0)/float64(b.N), "cpu-ns/op")
			})
		}
	}
}

// TestDF65Phases prints the wall time of each publication phase
// (ZEROS3_DF65_PHASES=1): records added, Finish (index, footer, fsync),
// verifyPackExact, and the remaining publication.
func TestDF65Phases(t *testing.T) {
	if os.Getenv("ZEROS3_DF65_PHASES") == "" {
		t.Skip("set ZEROS3_DF65_PHASES=1")
	}
	for _, shape := range []struct{ packBytes, recBytes int }{{1 << 20, 16 << 10}, {4 << 20, 64 << 10}, {64 << 20, 128 << 10}} {
		store, err := OpenStore(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		n := shape.packBytes / shape.recBytes
		sums, data := df65Records(uint64(shape.packBytes)|0x65, n, shape.recBytes)
		var add, fin, ver, pub time.Duration
		const reps = 20
		for k := range reps {
			binary.LittleEndian.PutUint64(data[0], uint64(k))
			sums[0] = sha256.Sum256(data[0])
			t0 := time.Now()
			pb, err := store.newPackBuilder(tierHot, nil, n)
			if err != nil {
				t.Fatal(err)
			}
			for i := range data {
				pb.Add(sums[i], data[i])
			}
			t1 := time.Now()
			path, entries, err := pb.Finish()
			if err != nil {
				t.Fatal(err)
			}
			t2 := time.Now()
			info, err := verifyPackExact(path, entries, pb.sum)
			if err != nil {
				t.Fatal(err)
			}
			t3 := time.Now()
			if _, err := store.publishCheckedPack(tierHot, path, entries, info, nil); err != nil {
				t.Fatal(err)
			}
			t4 := time.Now()
			add, fin, ver, pub = add+t1.Sub(t0), fin+t2.Sub(t1), ver+t3.Sub(t2), pub+t4.Sub(t3)
		}
		t.Logf("%dMiB/%dKiB: add %v finish %v verify %v publish %v (per pack)", shape.packBytes>>20, shape.recBytes>>10,
			add/reps, fin/reps, ver/reps, pub/reps)
		store.Close()
	}
}

// df65IO returns the process's syscall bytes read and written (/proc/self/io
// rchar, wchar) and the count of write syscalls.
func df65IO() (rchar, wchar, syscw int64) {
	b, err := os.ReadFile("/proc/self/io")
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		n, _ := strconv.ParseInt(v, 10, 64)
		switch k {
		case "rchar":
			rchar = n
		case "wchar":
			wchar = n
		case "syscw":
			syscw = n
		}
	}
	return
}

// BenchmarkDF65Large: PutObject-sized ingest (MD5 on) of objects with one or
// two full direct packs and a remainder that is published as a pack or goes
// loose (below directPackTarget/packMinFraction), novel bodies, c1.
func BenchmarkDF65Large(b *testing.B) {
	for _, mib := range []int{66, 70, 74, 134} {
		b.Run(fmt.Sprintf("%dMiB", mib), func(b *testing.B) {
			size := mib << 20
			store, err := OpenStore(b.TempDir())
			if err != nil {
				b.Fatal(err)
			}
			defer store.Close()
			ring := min(b.N, 3)
			bodies := make([][]byte, ring)
			for i := range bodies {
				bodies[i] = df57Body(uint64(size)<<8|uint64(i)|0x6500, size)
			}
			opt := ingestOptions{size: int64(size)}
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			var cpu, rd, wr, nw int64
			for i := range b.N {
				b.StopTimer()
				body := bodies[i%ring]
				for off := 0; off+8 <= len(body); off += 512 { // every chunk novel
					body[off] ^= byte(i + 1)
				}
				b.StartTimer()
				c0 := df59CPU()
				r0, w0, n0 := df65IO()
				if _, err := store.ingestStream(&df60Reader{data: body, frag: 64 << 10}, true, opt); err != nil {
					b.Fatal(err)
				}
				r1, w1, n1 := df65IO()
				cpu, rd, wr, nw = cpu+df59CPU()-c0, rd+r1-r0, wr+w1-w0, nw+n1-n0
			}
			b.ReportMetric(float64(cpu)/float64(b.N), "cpu-ns/op")
			b.ReportMetric(float64(wr)/float64(b.N)/float64(size), "wbytes/B")
			b.ReportMetric(float64(rd)/float64(b.N)/float64(size), "rbytes/B")
			b.ReportMetric(float64(nw)/float64(b.N), "writes/op")
		})
	}
}

// df65FailReader serves data and then fails.
type df65FailReader struct {
	data []byte
	frag int
}

func (r *df65FailReader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, errors.New("df65: body interrupted")
	}
	n := copy(p[:min(len(p), r.frag)], r.data)
	r.data = r.data[n:]
	return n, nil
}

// BenchmarkDF65Abort: a 200 MiB upload whose body fails after 190 MiB (two
// full packs finishing in the background, a third being staged). Charged: the
// whole failed request, and the bytes left in packs/ afterwards.
func BenchmarkDF65Abort(b *testing.B) {
	const size, fail = 200 << 20, 190 << 20
	store, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	body := df57Body(0x65ab, size)
	b.ReportAllocs()
	b.ResetTimer()
	var cpu int64
	for i := range b.N {
		b.StopTimer()
		for off := 0; off+8 <= fail; off += 512 {
			body[off] ^= byte(i + 1)
		}
		b.StartTimer()
		c0 := df59CPU()
		if _, err := store.ingestStream(&df65FailReader{data: body[:fail], frag: 64 << 10}, true, ingestOptions{size: size}); err == nil {
			b.Fatal("the interrupted body was accepted")
		}
		cpu += df59CPU() - c0
	}
	b.StopTimer()
	packs, _ := filepath.Glob(filepath.Join(store.root, "packs", "*.pack"))
	b.ReportMetric(float64(cpu)/float64(b.N), "cpu-ns/op")
	b.ReportMetric(float64(len(packs))/float64(b.N), "packs/op")
}
