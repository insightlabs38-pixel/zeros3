package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"time"
)

type counter struct {
	io.ReaderAt
	calls, requested, received int64
}

func (r *counter) ReadAt(p []byte, o int64) (int, error) {
	r.calls++
	r.requested += int64(len(p))
	n, e := r.ReaderAt.ReadAt(p, o)
	r.received += int64(n)
	return n, e
}

type record struct {
	Model, Prefix string
	Size          int64
	PrefixSHA256  string `json:"prefix_sha256"`
}

func main() {
	root := os.Args[1]
	raw, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil {
		panic(e)
	}
	var models []record
	if e = json.Unmarshal(raw, &models); e != nil {
		panic(e)
	}
	for _, r := range models {
		b, e := os.ReadFile(filepath.Join(root, r.Prefix))
		if e != nil {
			panic(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != r.PrefixSHA256 {
			panic("source digest")
		}
		run(r.Model, bytes.NewReader(b), r.Size)
	}
	for _, path := range os.Args[2:] {
		f, e := os.Open(path)
		if e != nil {
			panic(e)
		}
		st, e := f.Stat()
		if e != nil {
			panic(e)
		}
		run(filepath.Base(path), f, st.Size())
		f.Close()
	}
}
func run(name string, source io.ReaderAt, size int64) {
	lim := repGGLimits{MaxMeta: 64 << 20, MaxTensors: 1 << 16, MaxKV: 1 << 18, MaxString: 1 << 20}
	want, e := repGGParse(source, size, lim)
	if e != nil {
		fmt.Printf("name=%s STOCK_ERROR=%v\n", name, e)
		return
	}
	fmt.Printf("name=%s metadata=%d tensors=%d kv=%d size=%d\n", name, want.InfoEnd, len(want.Tensors), len(want.KVs), size)
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 7; j++ {
			mode := (rep + j) % 7
			c := &counter{ReaderAt: source}
			var m, n runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&m)
			start := time.Now()
			var got *repGGFile
			var err error
			if mode == 0 {
				got, err = repGGParse(c, size, lim)
			} else {
				got, err = refGGParse(c, size, lim, mode)
			}
			dt := time.Since(start)
			runtime.ReadMemStats(&n)
			if err != nil || !reflect.DeepEqual(got, want) {
				panic(fmt.Sprintf("mismatch %s %d %v", name, mode, err))
			}
			// Model, not measured link: one 5ms request startup and 100 MB/s transport.
			modelMS := float64(c.calls)*5 + float64(c.received)/1e5
			fmt.Printf("mode=%d rep=%d calls=%d requested=%d received=%d alloc=%d wall_ns=%d model_ms=%s\n", mode, rep, c.calls, c.requested, c.received, n.TotalAlloc-m.TotalAlloc, dt.Nanoseconds(), strconv.FormatFloat(modelMS, 'f', 3, 64))
		}
	}
}
