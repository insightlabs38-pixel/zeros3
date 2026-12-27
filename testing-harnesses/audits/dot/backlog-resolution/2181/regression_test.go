package main

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBacklogNativeZstdFrameTransport2181(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	for _, p := range []string{"/tmp/zs-base223/zeros3.go", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/go", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", "/tmp/zs-resume/studies/2117/actual.h5", "/tmp/zs-resume/studies/2170/sdists/zarr-3.5.0.tar.gz"} {
		t.Run(filepath.Base(p), func(t *testing.T) {
			raw, e := os.ReadFile(p)
			must(e)
			raw = raw[:min(len(raw), 4<<20)]
			sha := sha256.Sum256(raw)
			x := exec.Command("zstd", "-q", "-3", "-c")
			x.Stdin = bytes.NewReader(raw)
			ref, e := x.Output()
			must(e)
			for _, frame := range []int{64 << 10, 256 << 10, 1 << 20, len(raw)} {
				for pair := 0; pair < 3; pair++ {
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					var encoded bytes.Buffer
					for at := 0; at < len(raw); at += frame {
						end := min(len(raw), at+frame)
						q := arrayZstd(raw[at:end], true)
						encoded.Write(q)
					}
					wall := time.Since(start)
					runtime.ReadMemStats(&b)
					// Independent external decoder accepts complete concatenated standard frames.
					c := exec.Command("zstd", "-q", "-dc")
					c.Stdin = bytes.NewReader(encoded.Bytes())
					out, e := c.Output()
					must(e)
					if sha256.Sum256(out) != sha || len(out) != len(raw) {
						t.Fatal("external exact concatenated decode")
					}
					h := sha256.New()
					lim := repZSDefaultLimits()
					lim.MaxTotalDecoded = int64(len(raw))
					lim.MaxFrameDecoded = int64(len(raw))
					v, e := repZSParse(bytes.NewReader(encoded.Bytes()), io.MultiWriter(h), nil, repZSOptions{repZSLimits: lim, NoSeqModel: true})
					must(e)
					if !bytes.Equal(h.Sum(nil), sha[:]) || v.Stats.PlainBytes != int64(len(raw)) {
						t.Fatal("native exact concatenated decode")
					}
					wire := encoded.Len()
					advantage := len(raw) - wire
					var crossover float64
					if advantage > 0 {
						crossover = float64(advantage) * 8 / wall.Seconds() / 1e6
					}
					t.Logf("actual pair=%d frame=%d body=%d wire=%d external-zstd3=%d native-encode-wall=%v alloc=%d encode-only-crossover-Mbit=%.2f", pair, frame, len(raw), wire, len(ref), wall, b.TotalAlloc-a.TotalAlloc, crossover)
				}
			}
		})
	}
}
