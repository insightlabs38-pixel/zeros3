package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type ma84ModelInput struct {
	*bytes.Reader
	n, calls int64
}

func (r *ma84ModelInput) ReadAt(p []byte, off int64) (int, error) {
	r.calls++
	n, e := r.Reader.ReadAt(p, off)
	r.n += int64(n)
	return n, e
}

func ma84ModelFile(t testing.TB, name string) ([]byte, int64) {
	t.Helper()
	root := os.Getenv("MA84_MODELS")
	p := filepath.Join(root, name)
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	n := int64(len(b))
	if raw, e := os.ReadFile(p + ".size"); e == nil {
		n, e = strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
		if e != nil {
			t.Fatal(e)
		}
	} else if !os.IsNotExist(e) {
		t.Fatal(e)
	}
	return b, n
}

func ma84ModelCases(t testing.TB) []string {
	t.Helper()
	paths, e := filepath.Glob(filepath.Join(os.Getenv("MA84_MODELS"), "*.safetensorshdr"))
	if e != nil {
		t.Fatal(e)
	}
	list := []string{"gpt2.safetensors", "story.gguf", "qwen.header"}
	for _, p := range paths {
		list = append(list, filepath.Base(p))
	}
	return list
}

func ma84ModelParse(t testing.TB, name string, b []byte, n int64, full bool) (any, int64, int64) {
	t.Helper()
	r := &ma84ModelInput{Reader: bytes.NewReader(b)}
	if strings.HasSuffix(name, ".safetensors") || strings.HasSuffix(name, ".safetensorshdr") {
		f, e := repSTParse(r, n, repSTOptions{})
		if e != nil {
			t.Fatal(e)
		}
		if full {
			for i, v := range f.Tensors {
				got, ok := f.Lookup(v.Name)
				if !ok || got != &f.Tensors[i] {
					t.Fatal("bad tensor name lookup")
				}
			}
			if int64(len(b)) == n {
				var out bytes.Buffer
				if e = f.Rebuild(&out, bytes.NewReader(b)); e != nil || !bytes.Equal(out.Bytes(), b) {
					t.Fatalf("rebuild changed bytes: %v", e)
				}
			}
		}
		return f, r.n, r.calls
	}
	f, e := repGGParse(r, n, repGGLimits{})
	if e != nil {
		t.Fatal(e)
	}
	if full {
		var p int64
		for _, v := range f.Segments() {
			if v.Begin != p || v.End < v.Begin {
				t.Fatalf("not contiguous at %+v", v)
			}
			p = v.End
		}
		if p != n {
			t.Fatal("missing final region")
		}
		for i, kv := range f.KVs {
			got, ok := f.Lookup(kv.Key)
			if !ok || got != &f.KVs[i] {
				t.Fatal("bad metadata lookup")
			}
		}
	}
	return f, r.n, r.calls
}

func TestMA84Models(t *testing.T) {
	for _, name := range ma84ModelCases(t) {
		t.Run(name, func(t *testing.T) {
			b, n := ma84ModelFile(t, name)
			f, br, c := ma84ModelParse(t, name, b, n, true)
			j, e := json.Marshal(f)
			if e != nil {
				t.Fatal(e)
			}
			t.Logf("model %s size=%d available=%d output=%x read=%d calls=%d", name, n, len(b), sha256.Sum256(j), br, c)
		})
	}
}

func TestMA84ModelLimits(t *testing.T) {
	cases := []struct {
		name, head string
		data       int
		limit      int
		want       error
	}{
		{"empty-padded", "{} \r\n\t", 0, 0, nil},
		{"ordered-empty", `{"b":{"dtype":"U8","shape":[0],"data_offsets":[0,0]},"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]}}`, 0, 0, nil},
		{"dup", `{"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]},"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]}}`, 0, 0, repSTErrMalformed},
		{"dup-metadata", `{"__metadata__":{},"__metadata__":{}}`, 0, 0, repSTErrMalformed},
		{"tail", `{}#`, 0, 0, repSTErrMalformed},
		{"dtype", `{"a":{"dtype":"UNKNOWN","shape":[0],"data_offsets":[0,0]}}`, 0, 0, repSTErrUnsupDType},
		{"gap", `{"a":{"dtype":"U8","shape":[1],"data_offsets":[1,2]}}`, 2, 0, repSTErrMalformed},
		{"count", `{"a":{"dtype":"U8","shape":[0],"data_offsets":[0,0]},"b":{"dtype":"U8","shape":[0],"data_offsets":[0,0]}}`, 0, 1, repSTErrLimit},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b := append(binary.LittleEndian.AppendUint64(nil, uint64(len(c.head))), c.head...)
			b = append(b, make([]byte, c.data)...)
			f, e := repSTParse(bytes.NewReader(b), int64(len(b)), repSTOptions{MaxTensors: c.limit})
			if !errors.Is(e, c.want) {
				t.Fatalf("expected %v got %v", c.want, e)
			}
			if c.want == nil {
				r, _ := json.Marshal(f)
				t.Logf("limit %s %x", c.name, sha256.Sum256(r))
			} else {
				t.Logf("limit %s %v", c.name, e)
			}
		})
	}
	b, n := ma84ModelFile(t, "qwen.header")
	for _, sz := range []int{24, 4096, 1 << 16, 1 << 18, 1 << 20} {
		_, e := repGGParse(bytes.NewReader(b[:sz]), n, repGGLimits{})
		if e == nil || !errors.Is(e, repGGErrFormat) {
			t.Fatalf("short metadata %d => %v", sz, e)
		}
		t.Logf("limit qwen-short-%d %v", sz, e)
	}
	// Initial-parsing ReaderAt receives an independent layout checksum;
	// artificial errors inside the required header are never silently accepted.
	if _, e := repGGParse(io.NewSectionReader(bytes.NewReader(b), 0, 164), n, repGGLimits{}); e == nil {
		t.Fatal("short reader passed")
	}
}

func BenchmarkMA84Models(b *testing.B) {
	for _, name := range ma84ModelCases(b) {
		b.Run(name, func(b *testing.B) {
			p, n := ma84ModelFile(b, name)
			b.ResetTimer()
			b.ReportAllocs()
			var bytesTotal, callsTotal int64
			for i := 0; i < b.N; i++ {
				f, br, c := ma84ModelParse(b, name, p, n, false)
				if f == nil {
					b.Fatal(fmt.Sprint(name))
				}
				bytesTotal += br
				callsTotal += c
			}
			b.ReportMetric(float64(bytesTotal)/float64(b.N), "read-B/op")
			b.ReportMetric(float64(callsTotal)/float64(b.N), "reads/op")
		})
	}
}
