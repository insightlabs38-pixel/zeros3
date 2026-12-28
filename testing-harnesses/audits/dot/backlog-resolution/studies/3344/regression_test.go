package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func shuffleBytes3344(raw []byte, w int) []byte {
	n := len(raw) / w
	b := make([]byte, len(raw))
	for i := 0; i < n; i++ {
		for j := 0; j < w; j++ {
			b[j*n+i] = raw[i*w+j]
		}
	}
	return b
}
func unshuffleBytes3344(b []byte, w int) []byte {
	n := len(b) / w
	raw := make([]byte, len(b))
	for i := 0; i < n; i++ {
		for j := 0; j < w; j++ {
			raw[i*w+j] = b[j*n+i]
		}
	}
	return raw
}
func shuffleBits3344(raw []byte, w int) []byte {
	n := len(raw) / w
	plane := (n + 7) / 8
	b := make([]byte, w*8*plane)
	for i := 0; i < n; i++ {
		for j := 0; j < w; j++ {
			v := raw[i*w+j]
			for k := 0; k < 8; k++ {
				b[(j*8+k)*plane+i/8] |= ((v >> uint(k)) & 1) << uint(i%8)
			}
		}
	}
	return b
}
func unshuffleBits3344(b []byte, n, w int) []byte {
	plane := (n + 7) / 8
	raw := make([]byte, n*w)
	for i := 0; i < n; i++ {
		for j := 0; j < w; j++ {
			var v byte
			for k := 0; k < 8; k++ {
				v |= ((b[(j*8+k)*plane+i/8] >> uint(i%8)) & 1) << uint(k)
			}
			raw[i*w+j] = v
		}
	}
	return raw
}
func TestBacklogNativeShuffleVector3344(t *testing.T) {
	var src []struct {
		Name, File, SHA string
		Rows, Dimension int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/3339/out/source.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &src); e != nil {
		t.Fatal(e)
	}
	for _, x := range src {
		raw, e := os.ReadFile(filepath.Join("/workspace/scratch/59970b1bf780/zs-vector-raw3337", x.File))
		if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != x.SHA {
			t.Fatal("actual source pin", x.Name, e)
		}
		w := 1
		if x.Name == "HAR-f32" {
			w = 4
		} else if x.Name == "HAR-f64" {
			w = 8
		}
		for _, block := range []int{32, 64, 128} {
			step := block * x.Dimension * w
			var cost [3]int64
			var wall [3]time.Duration
			for i := 0; i < len(raw); i += step {
				a := raw[i:min(i+step, len(raw))]
				for mode := 0; mode < 3; mode++ {
					start := time.Now()
					var q []byte
					switch mode {
					case 0:
						q = a
					case 1:
						q = shuffleBytes3344(a, w)
					case 2:
						q = shuffleBits3344(a, w)
					}
					wire := arrayZstd(q, true)
					v, e := arrayUnzstd(wire, int64(len(q)))
					if e != nil {
						t.Fatal(e)
					}
					switch mode {
					case 1:
						v = unshuffleBytes3344(v, w)
					case 2:
						v = unshuffleBits3344(v, len(a)/w, w)
					}
					if !bytes.Equal(v, a) {
						t.Fatal("native exact shuffle", x.Name, mode)
					}
					cost[mode] += int64(len(wire) + 176)
					wall[mode] += time.Since(start)
				}
			}
			t.Logf("actual %s block=%d raw/byte/bit native cost=%d/%d/%d wall=%v/%v/%v", x.Name, block, cost[0], cost[1], cost[2], wall[0], wall[1], wall[2])
		}
	}
}
