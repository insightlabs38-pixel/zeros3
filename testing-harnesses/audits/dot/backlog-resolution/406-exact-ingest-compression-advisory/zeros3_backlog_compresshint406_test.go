package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type hint406Row struct {
	sha                      [32]byte
	raw                      []byte
	sample, whole, histogram bool
	packed                   int
}

func hint406MemProbe(raw, buf []byte) []byte {
	if len(raw) <= len(buf) {
		return raw
	}
	half := len(buf) / 2
	for i := range 2 {
		off := min((2*i+1)*len(raw)/4, len(raw)-half)
		copy(buf[i*half:(i+1)*half], raw[off:off+half])
	}
	return buf
}
func TestBacklogCompressionHint406(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	fixtures := []struct{ name, path string }{
		{"Go", "base151/zeros3.go"},
		{"CLDR", "ingest84/corpus/real-cldr-crd-concat"},
		{"ELF", "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"},
		{"gzip", "ext94/exact-image-cache/a3.ext4.gz"},
	}
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(root, f.path))
			if e != nil {
				t.Fatal(e)
			}
			b = b[:min(len(b), 16<<20)]
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			chunker := newCDCChunker(bytes.NewReader(b))
			defer chunker.release()
			rows := []hint406Row{}
			seen := map[[32]byte]bool{}
			for {
				raw, e := chunker.nextView()
				if e == io.EOF {
					break
				}
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.Sum256(raw)
				if seen[h] {
					continue
				}
				seen[h] = true
				rows = append(rows, hint406Row{sha: h, raw: bytes.Clone(raw)})
				if _, e = s.casWriteSum(h, raw); e != nil {
					t.Fatal(e)
				}
			}
			cp := newBlockCompressor(true, 0)
			buf := make([]byte, 8192)
			checkBuf := make([]byte, 8192)
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			for i := range rows {
				r := &rows[i]
				p := hint406MemProbe(r.raw, buf)
				_, codec := cp.encodeIndependent(p)
				r.sample = codec != packCodecRaw
			}
			memTime := time.Since(at)
			runtime.ReadMemStats(&z)
			memAlloc := z.TotalAlloc - a.TotalAlloc
			cp = newBlockCompressor(true, 0)
			runtime.ReadMemStats(&a)
			at = time.Now()
			var sampleRead int64
			for i := range rows {
				r := &rows[i]
				n, e := looseProbe(s.chunkPath(r.sha), int64(len(r.raw)), buf)
				if e != nil {
					t.Fatal(e)
				}
				sampleRead += int64(n)
				p := hint406MemProbe(r.raw, checkBuf)
				if !bytes.Equal(p, buf[:n]) {
					t.Fatal("sample mismatch")
				}
				_, codec := cp.encodeIndependent(buf[:n])
				if (codec != packCodecRaw) != r.sample {
					t.Fatal("hint mismatch")
				}
			}
			diskTime := time.Since(at)
			runtime.ReadMemStats(&z)
			diskAlloc := z.TotalAlloc - a.TotalAlloc
			cp = newBlockCompressor(true, 0)
			at = time.Now()
			for i := range rows {
				r := &rows[i]
				payload, codec := cp.encode(r.raw)
				r.whole = codec != packCodecRaw
				r.packed = len(payload)
				r.histogram = lzrcWorthTrying(r.raw[:min(16<<10, len(r.raw))])
			}
			fullTime := time.Since(at)
			var sampleFN, sampleFP, histFN, histFP int
			var total, savings, missSavings int64
			for _, r := range rows {
				total += int64(len(r.raw))
				saving := int64(len(r.raw) - r.packed)
				savings += saving
				if r.whole && !r.sample {
					sampleFN++
					missSavings += saving
				}
				if r.sample && !r.whole {
					sampleFP++
				}
				if r.whole && !r.histogram {
					histFN++
				}
				if r.histogram && !r.whole {
					histFP++
				}
				raw, e := s.casRead(r.sha)
				if e != nil || !bytes.Equal(raw, r.raw) {
					t.Fatal("native CAS read mismatch", e)
				}
			}
			// Exact producer bits: reuse only as an advisory for the same sampler and
			// codec profile, not a proof and not a replacement for the actual writer.
			t.Logf("family=%s native_unique_chunks=%d bytes=%d sample_bytes=%d exact_bits=%d memory_probe=%s memory_alloc=%d disk_probe=%s disk_alloc=%d whole_encode=%s whole_saving=%d sample_false_negative=%d sample_false_positive=%d missed_saving=%d histogram_false_negative=%d histogram_false_positive=%d", f.name, len(rows), total, sampleRead, len(rows), memTime, memAlloc, diskTime, diskAlloc, fullTime, savings, sampleFN, sampleFP, missSavings, histFN, histFP)
		})
	}
}
