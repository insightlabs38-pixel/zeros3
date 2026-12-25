package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

type woven677Counter struct {
	enabled                                     atomic.Bool
	calls, stock, exact, stockN, exactN, unique atomic.Int64
}

var backlogWoven677 woven677Counter

func (c *woven677Counter) reset() {
	for _, x := range []*atomic.Int64{&c.calls, &c.stock, &c.exact, &c.stockN, &c.exactN, &c.unique} {
		x.Store(0)
	}
}
func (c *woven677Counter) observe(src []ftSource, a, b []bool) {
	c.calls.Add(1)
	var stock, exact, stockN, exactN, unique int64
	seen := map[[32]byte]bool{}
	for i, x := range src {
		if a[i] {
			stock += x.clen
			stockN++
			if !seen[x.sum] {
				seen[x.sum] = true
				unique += x.clen
			}
		}
		if b[i] {
			exact += x.clen
			exactN++
		}
	}
	c.stock.Add(stock)
	c.exact.Add(exact)
	c.stockN.Add(stockN)
	c.exactN.Add(exactN)
	c.unique.Add(unique)
}

type woven677Tensor struct {
	name, dtype      string
	rows, cols, elem int
	data             []byte
}

func woven677Load(t *testing.T, path string) []woven677Tensor {
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if len(b) < 8 {
		t.Fatal("tensor file")
	}
	n := int(binary.LittleEndian.Uint64(b))
	if n > len(b)-8 {
		t.Fatal("tensor header")
	}
	var h map[string]json.RawMessage
	if e = json.Unmarshal(b[8:8+n], &h); e != nil {
		t.Fatal(e)
	}
	var keys []string
	for k := range h {
		if k != "__metadata__" {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	var out []woven677Tensor
	for _, k := range keys {
		var v struct {
			Dtype       string
			Shape       []int
			DataOffsets []int `json:"data_offsets"`
		}
		if e = json.Unmarshal(h[k], &v); e != nil {
			t.Fatal(e)
		}
		if len(v.Shape) != 2 || len(v.DataOffsets) != 2 || v.Dtype != "BF16" {
			continue
		}
		a, z := v.DataOffsets[0], v.DataOffsets[1]
		if a < 0 || z < a || z > len(b)-8-n || z-a != v.Shape[0]*v.Shape[1]*2 {
			t.Fatal("exact source tensor", k)
		}
		out = append(out, woven677Tensor{k, v.Dtype, v.Shape[0], v.Shape[1], 2, b[8+n+a : 8+n+z]})
	}
	if len(out) == 0 {
		t.Fatal("no actual BF16 tensors")
	}
	return out
}
func woven677Write(t *testing.T, dir string, tt []woven677Tensor, ranks int) map[string][]byte {
	if e := os.MkdirAll(dir, 0700); e != nil {
		t.Fatal(e)
	}
	out := map[string][]byte{}
	for rank := 0; rank < ranks; rank++ {
		h := map[string]any{}
		meta := map[string]any{}
		var body []byte
		for _, x := range tt {
			c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
			if c0 == c1 {
				t.Fatal("empty layout")
			}
			start := len(body)
			for row := 0; row < x.rows; row++ {
				body = append(body, x.data[(row*x.cols+c0)*x.elem:(row*x.cols+c1)*x.elem]...)
			}
			h[x.name] = map[string]any{"dtype": x.dtype, "shape": []int{x.rows, c1 - c0}, "data_offsets": []int{start, len(body)}}
			meta[x.name] = map[string]any{"saved_offsets": []int{0, c0}}
		}
		if ranks > 1 {
			m, e := json.Marshal(meta)
			if e != nil {
				t.Fatal(e)
			}
			h["__metadata__"] = map[string]string{"DCP_SHARDING_INFO": string(m)}
		}
		header, e := json.Marshal(h)
		if e != nil {
			t.Fatal(e)
		}
		b := binary.LittleEndian.AppendUint64(nil, uint64(len(header)))
		b = append(b, header...)
		b = append(b, body...)
		name := fmt.Sprintf("rank-%02d.safetensors", rank)
		if e = os.WriteFile(filepath.Join(dir, name), b, 0600); e != nil {
			t.Fatal(e)
		}
		out[name] = b
	}
	return out
}
func TestBacklogNativeWovenCoverage677(t *testing.T) {
	model := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_677_MODEL"))
	// Controlled wide matrix uses actual source bytes with a deliberately different shape.
	var data []byte
	for _, x := range model {
		data = append(data, x.data...)
	}
	if len(data) < 8<<20 {
		t.Fatal("wide control bytes")
	}
	wide := []woven677Tensor{{"controlled-wide.weight", "BF16", 64, 65536, 2, data[:8<<20]}}
	for _, v := range []struct {
		name    string
		tensors []woven677Tensor
	}{{"actual-Qwen-shapes", model}, {"wide-stride-control", wide}} {
		t.Run(v.name, func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			host := t.TempDir()
			full := filepath.Join(host, "full")
			woven677Write(t, full, v.tensors, 1)
			a, e := s.CheckpointSave(full, "", 0, nil, false, false)
			if e != nil {
				t.Fatal(e)
			}
			for _, ranks := range []int{8, 16} {
				dir := filepath.Join(host, fmt.Sprintf("ranks-%d", ranks))
				wanted := woven677Write(t, dir, v.tensors, ranks)
				var like []string
				if ranks == 16 {
					like = []string{volKeyOf(a.Root.Tree, a.Root.Gen)}
				}
				b, e := s.CheckpointSave(dir, a.Root.Tree, 0, like, false, false)
				if e != nil {
					t.Fatal(e)
				}
				r, e := s.FileTreeOpenReader(b.Root.Tree, b.Root.Gen)
				if e != nil {
					t.Fatal(e)
				}
				if !r.root.woven {
					t.Fatal("expected native woven file representation", v.name, ranks)
				}
				var keys []string
				for k := range wanted {
					keys = append(keys, k)
				}
				slices.Sort(keys)
				for _, size := range []int{4096, 65536, 262144} {
					c := &backlogWoven677
					c.reset()
					c.enabled.Store(true)
					at := time.Now()
					var logical int64
					for q := 0; q < 32; q++ {
						k := keys[q%len(keys)]
						want := wanted[k]
						f, e := r.Open(k)
						if e != nil {
							t.Fatal(e)
						}
						if len(want) < size {
							continue
						}
						off := int64((q * 73471) % (len(want) - size + 1))
						got := make([]byte, size)
						n, e := f.ReadAt(got, off)
						if e != nil && e != io.EOF || n != size || !bytes.Equal(got, want[off:off+int64(size)]) {
							t.Fatal("actual rank selected bytes", k, off, n, e)
						}
						logical += int64(size)
					}
					c.enabled.Store(false)
					if c.calls.Load() == 0 {
						t.Fatal("no selected native woven reads", v.name, ranks, size)
					}
					t.Logf("woven_coverage family=%s ranks=%d request=%d native_calls=%d logical_bytes=%d stock_source_bytes=%d exact_source_bytes=%d stock_sources=%d exact_sources=%d unique_source_bytes=%d measured_wall=%s", v.name, ranks, size, c.calls.Load(), logical, c.stock.Load(), c.exact.Load(), c.stockN.Load(), c.exactN.Load(), c.unique.Load(), time.Since(at))
				}
				for _, k := range keys {
					want := wanted[k]
					f, e := r.Open(k)
					if e != nil {
						t.Fatal(e)
					}
					got := make([]byte, len(want))
					n, e := f.ReadAt(got, 0)
					if e != nil && e != io.EOF || n != len(want) || !bytes.Equal(got, want) {
						t.Fatal("exact full native rank", k, n, e)
					}
				}
				if e = r.Close(); e != nil {
					t.Fatal(e)
				}
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
		})
	}
}
