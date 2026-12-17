package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"testing"
)

type ma4872Sink struct {
	header http.Header
	sha    [32]byte
	n      int
	status int
}

func (w *ma4872Sink) Header() http.Header    { return w.header }
func (w *ma4872Sink) WriteHeader(status int) { w.status = status }
func (w *ma4872Sink) Write(data []byte) (int, error) {
	w.sha = sha256.Sum256(data)
	w.n = len(data)
	return w.n, nil
}
func TestMA4872Isolate(t *testing.T) {
	old := borrowDescriptorChunksMA4864.Load()
	defer borrowDescriptorChunksMA4864.Store(old)
	for _, n := range []int{0, 1, 3073, 8193} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var refs []chunkRef
			if n > 0 {
				refs = make([]chunkRef, n)
				for i := range refs {
					refs[i] = chunkRef{SHA256: fmt.Sprintf("%064x", i+1), Length: int64(i%65536 + 1)}
				}
			}
			d := syncObjectDescriptor{Protocol: 1, Bucket: "b", Key: "é<&", Metadata: map[string]string{"x": "<x>"}}
			w := &ma4872Sink{header: make(http.Header)}
			borrowDescriptorChunksMA4864.Store(false)
			writeDescriptorChunkViewMA4864(w, d, refs)
			want, bytes := w.sha, w.n
			borrowDescriptorChunksMA4864.Store(true)
			writeDescriptorChunkViewMA4864(w, d, refs)
			if w.sha != want || w.n != bytes || w.status != http.StatusOK {
				t.Fatal("isolated response bytes changed")
			}
			runtime.GC()
			pct := debug.SetGCPercent(-1)
			defer debug.SetGCPercent(pct)
			for r := range 3 {
				for j := range 3 {
					arm := (r + j) % 3
					borrowDescriptorChunksMA4864.Store(arm == 1)
					writeDescriptorChunkViewMA4864(w, d, refs)
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					const count = 16
					for range count {
						writeDescriptorChunkViewMA4864(w, d, refs)
						if w.sha != want || w.n != bytes {
							t.Fatal("nonexact response")
						}
					}
					runtime.ReadMemStats(&b)
					t.Logf("MA4872 refs=%d r=%d arm=%d wire=%d per_alloc=%d per_malloc=%.2f nominal=%d",
						n, r, arm, bytes, (b.TotalAlloc-a.TotalAlloc)/count, float64(b.Mallocs-a.Mallocs)/count, 24*n)
				}
			}
		})
	}
}
