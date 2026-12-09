package main

// DF60 pipelined-ingest workloads (compute-only and store-backed), shared by
// A/B binaries. Bodies are generated outside timing; cpu-ns/op is process CPU
// (all goroutines, user+sys) per operation.
//
//	go test -run '^$' -bench 'DF60' -benchmem

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

// df60Serial is the serial ingest loop of ingestStream over a sink (first
// chunk hashed once, chunk refs encoded): the compute reference.
func df60Serial(r io.Reader, withMD5 bool, sink chunkSink) (ingestResult, error) {
	res := ingestResult{chunks: []chunkRef{}}
	objSum := sha256.New()
	var etag hash.Hash
	if withMD5 {
		etag = md5.New()
	}
	c := newCDCChunker(r)
	defer c.release()
	for {
		chunk, err := c.nextView()
		if err == io.EOF {
			break
		}
		if err != nil {
			return res, err
		}
		var sum [32]byte
		if res.size == 0 {
			objSum.Write(chunk)
			objSum.Sum(sum[:0])
		} else {
			sum = sha256.Sum256(chunk)
			objSum.Write(chunk)
		}
		if err := sink.Put(sum, chunk); err != nil {
			return res, err
		}
		res.chunks = append(res.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk))})
		res.size += int64(len(chunk))
		if etag != nil {
			etag.Write(chunk)
		}
	}
	objSum.Sum(res.objSHA256[:0])
	if etag != nil {
		etag.Sum(res.etagMD5[:0])
	}
	return res, sink.Flush()
}

// df60Reader hands out a body in reads of at most frag bytes (0: whole).
type df60Reader struct {
	data []byte
	frag int
}

func (r *df60Reader) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	if r.frag > 0 && len(p) > r.frag {
		p = p[:r.frag]
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

// BenchmarkDF60Compute: CDC + every digest, discard sink, c concurrent
// clients (RunParallel with parallelism scaled to c per GOMAXPROCS).
func BenchmarkDF60Compute(b *testing.B) {
	s := &Store{}
	for _, size := range []int{2 << 20, 8 << 20, 32 << 20, 128 << 20} {
		body := df57Body(uint64(size)|0x60, size)
		for _, md := range []bool{true, false} {
			for _, clients := range []int{1, 2, 4} {
				if size > 32<<20 && clients > 1 {
					continue
				}
				for _, arm := range []string{"serial", "pipe"} {
					name := fmt.Sprintf("%dMiB/md5=%v/c%d/%s", size>>20, md, clients, arm)
					b.Run(name, func(b *testing.B) {
						b.SetBytes(int64(size))
						b.ReportAllocs()
						var left atomic.Int64
						left.Store(int64(b.N))
						done := make(chan struct{})
						b.ResetTimer()
						c0 := df59CPU()
						for range clients {
							go func() {
								defer func() { done <- struct{}{} }()
								for left.Add(-1) >= 0 {
									rd := &df60Reader{data: body, frag: 64 << 10}
									var err error
									if arm == "serial" {
										_, err = df60Serial(rd, md, discardSink{})
									} else {
										_, err = s.ingestPipelinedTo(rd, md, ingestOptions{size: int64(size)}, discardSink{})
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
	}
}

// BenchmarkDF60Store: ingestStream into a real store (direct-pack or
// segment route by size) with c concurrent clients, novel or repeated
// bodies, MD5 on (PutObject). Dispatch is the engine's own.
func BenchmarkDF60Store(b *testing.B) {
	for _, size := range []int{1 << 20, 2 << 20, 8 << 20, 32 << 20} {
		for _, mode := range []string{"novel", "repeat"} {
			for _, clients := range []int{1, 2, 4, 8} {
				b.Run(fmt.Sprintf("%dMiB/%s/c%d", size>>20, mode, clients), func(b *testing.B) {
					store, err := OpenStore(b.TempDir())
					if err != nil {
						b.Fatal(err)
					}
					defer store.Close()
					ring := max(clients*2, min(b.N, (256<<20)/size))
					bodies := make([][]byte, ring)
					for i := range bodies {
						seed := uint64(size)<<8 | uint64(i) | 0x6000
						if mode == "repeat" {
							seed = uint64(size)<<8 | 0x6000
						}
						bodies[i] = df57Body(seed, size)
					}
					opt := ingestOptions{size: int64(size)}
					if mode == "repeat" {
						if _, err := store.ingestStream(bytes.NewReader(bodies[0]), true, opt); err != nil {
							b.Fatal(err)
						}
					}
					var next atomic.Int64
					b.SetBytes(int64(size))
					b.ReportAllocs()
					done := make(chan struct{})
					b.ResetTimer()
					c0 := df59CPU()
					for range clients {
						go func() {
							defer func() { done <- struct{}{} }()
							for {
								i := next.Add(1) - 1
								if i >= int64(b.N) {
									return
								}
								if _, err := store.ingestStream(&df60Reader{data: bodies[int(i)%ring], frag: 64 << 10}, true, opt); err != nil {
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
}

// BenchmarkDF60Complete: CompleteMultipartUpload of a 64 MiB object in 8 MiB
// parts whose chunk proofs are not chained (re-ingest through CDC with the
// parts' verified chunk spans). Only the completion is timed and charged.
func BenchmarkDF60Complete(b *testing.B) {
	const size, partSize = 64 << 20, 8 << 20
	store, err := OpenStore(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	defer store.Close()
	store.writeMultipartAdopt = false
	if err := store.CreateBucket("b"); err != nil {
		b.Fatal(err)
	}
	body := df57Body(0x60c, size)
	b.SetBytes(size)
	b.ReportAllocs()
	var cpu int64
	b.ResetTimer()
	for i := range b.N {
		b.StopTimer()
		key := fmt.Sprintf("k%d", i)
		id, err := store.CreateMultipartUpload("b", key, "", nil)
		if err != nil {
			b.Fatal(err)
		}
		var parts []completedPart
		for n := 1; n*partSize <= size; n++ {
			body[(n-1)*partSize] = byte(i) // novel object, mostly repeated parts
			etag, err := store.UploadPart("b", key, id, n, body[(n-1)*partSize:n*partSize])
			if err != nil {
				b.Fatal(err)
			}
			parts = append(parts, completedPart{PartNumber: n, ETag: etag})
		}
		b.StartTimer()
		c0 := df59CPU()
		if _, _, err := store.CompleteMultipartUpload("b", key, id, parts); err != nil {
			b.Fatal(err)
		}
		cpu += df59CPU() - c0
	}
	b.ReportMetric(float64(cpu)/float64(b.N), "cpu-ns/op")
}

// TestDF60Memory (DF60_MEMORY=N): heap held by N concurrent pack-route
// ingests paused mid-body, bytes allocated per request, and heap in use one
// and two collections after they finish (pipeline buffers are pooled).
func TestDF60Memory(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("DF60_MEMORY"))
	if n == 0 {
		t.Skip("DF60_MEMORY unset")
	}
	for _, size := range []int{2 << 20, 8 << 20} {
		for _, mode := range []string{"repeat", "novel"} {
			store, err := OpenStore(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			base := df57Body(uint64(size)^0x60, size)
			if _, err := store.ingestStream(bytes.NewReader(base), true, ingestOptions{size: int64(size)}); err != nil {
				t.Fatal(err)
			}
			bodies := make([][]byte, n)
			for i := range bodies {
				bodies[i] = base
				if mode == "novel" {
					bodies[i] = df57Body(uint64(i)<<24|uint64(size), size)
				}
			}
			runtime.GC()
			runtime.GC()
			var before, during, after, after1, after2 runtime.MemStats
			runtime.ReadMemStats(&before)
			var held, done sync.WaitGroup
			gate := make(chan struct{})
			held.Add(n)
			done.Add(n)
			for i := range n {
				go func() {
					defer done.Done()
					if _, err := store.ingestStream(&df59Gate{data: bodies[i], gate: gate, held: &held}, true, ingestOptions{size: int64(size)}); err != nil {
						t.Error(err)
					}
				}()
			}
			held.Wait()
			runtime.ReadMemStats(&during)
			close(gate)
			done.Wait()
			runtime.ReadMemStats(&after)
			runtime.GC()
			runtime.ReadMemStats(&after1)
			runtime.GC()
			runtime.ReadMemStats(&after2)
			kib := func(a, b uint64) float64 { return float64(int64(a)-int64(b)) / float64(n) / 1024 }
			fmt.Printf("memory n=%d size=%dMiB %-6s held %8.1f KiB/req  alloc %8.1f KiB/req  inuse after 1 GC %8.1f, 2 GC %8.1f KiB/req\n",
				n, size>>20, mode, kib(during.HeapInuse, before.HeapInuse), float64(after.TotalAlloc-before.TotalAlloc)/float64(n)/1024, kib(after1.HeapInuse, before.HeapInuse), kib(after2.HeapInuse, before.HeapInuse))
			store.Close()
		}
	}
}
