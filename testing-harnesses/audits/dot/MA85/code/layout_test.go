package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func ma85LayoutAsset(t testing.TB, name string) []byte {
	t.Helper()
	if filepath.Ext(name) != ".onnx" {
		return ma85Data(t, name)
	}
	b, e := os.ReadFile(filepath.Join(os.Getenv("MA85_ONNX"), name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

type ma85Reader struct {
	*bytes.Reader
	calls, n int
}

func (r *ma85Reader) ReadAt(dst []byte, o int64) (int, error) {
	n, e := r.Reader.ReadAt(dst, o)
	r.calls++
	r.n += n
	return n, e
}
func TestMA85Layout(t *testing.T) {
	for _, name := range []string{"gpt2.safetensors", "story.gguf", "mnist.onnx", "bert.onnx"} {
		t.Run(name, func(t *testing.T) {
			data := ma85LayoutAsset(t, name)
			r := &ma85Reader{Reader: bytes.NewReader(data)}
			spans, e := repModelLayout(r, int64(len(data)))
			if name == "mnist.onnx" {
				if !errors.Is(e, errRepUnsupported) {
					t.Fatalf("legacy typed data: %v", e)
				}
				t.Logf("legacy MNIST remains opaque: %v", e)
				return
			}
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			named := 0
			var buffer []byte
			for _, v := range spans {
				key := repModelKey(v)
				h.Write(key[:])
				buffer = buffer[:0]
				buffer = binary.LittleEndian.AppendUint64(buffer, uint64(v.begin))
				buffer = binary.LittleEndian.AppendUint64(buffer, uint64(v.end))
				buffer = binary.LittleEndian.AppendUint64(buffer, uint64(v.width))
				h.Write(buffer)
				if len(v.name) != 0 {
					named++
				}
			}
			if named == 0 {
				t.Fatal("fixture had no named inline spans")
			}
			t.Logf("layout %s total=%d named=%d spans=%d fingerprint=%x logical_calls=%d read_bytes=%d", name, len(data), named, len(spans), h.Sum(nil), r.calls, r.n)
		})
	}
}
func BenchmarkMA85Layout(b *testing.B) {
	for _, name := range []string{"gpt2.safetensors", "story.gguf", "bert.onnx"} {
		b.Run(name, func(b *testing.B) {
			p := ma85LayoutAsset(b, name)
			var logical, count int64
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				r := &ma85Reader{Reader: bytes.NewReader(p)}
				v, e := repModelLayout(r, int64(len(p)))
				if e != nil || len(v) == 0 {
					b.Fatal(fmt.Sprint(e))
				}
				logical += int64(r.n)
				count += int64(r.calls)
			}
			b.ReportMetric(float64(logical)/float64(b.N), "reader-B/op")
			b.ReportMetric(float64(count)/float64(b.N), "reader-calls/op")
		})
	}
}
