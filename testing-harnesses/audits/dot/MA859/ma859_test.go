package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
)

func TestMA859NativeCheckedParquetRanges(t *testing.T) {
	for _, name := range []string{"pa_rg500", "pa_zstd_v1", "wide_snappy", "wide_plain", "wide_zstd"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../data/" + name + ".parquet")
			mustOK(t, e)
			l := newAuthLab(t)
			l.s.rep.hardCodecs.Store(true)
			l.put("shape.parquet", data)
			m := l.man("shape.parquet")
			root, _, e := l.s.repConstructAt(m, nil, nil, 0, true)
			if name == "wide_zstd" {
				if !errors.Is(e, errRepLimit) || !strings.Contains(e.Error(), "synchronous Parquet Zstd frame budget") {
					t.Fatalf("wide Zstd guard changed: %v", e)
				}
				return
			}
			mustOK(t, e)
			dig := sha256.Sum256(data)
			mustOK(t, l.s.authPublish(&authRecord{SHA: dig, Size: int64(len(data)), Gen: 1, Form: authFormRep, Root: root, Sketch: make([]uint64, 16)}))
			src := l.s.newRepSource(root.Descs, nil)
			c, e := (&repEnv{Src: src, Limits: repProdLimits}).open(root.Rep)
			mustOK(t, e)
			if c.Rep.Kind != repKindParquet {
				t.Fatal("not native Parquet")
			}
			raw, typed, e := repSCparseParquetRecipe(c)
			mustOK(t, e)
			control, e := repPQParseRecipe(raw, repStructuredParquetLimits())
			mustOK(t, e)
			if control.Size != typed.Size || len(control.Segs) != len(typed.Segs) {
				t.Fatal("parsed layout changed")
			}
			for _, sz := range []int{1, 4096, 65536} {
				at := max(0, (len(data)-sz)/2)
				sz = min(sz, len(data))
				var a, b bytes.Buffer
				get := func(id repPQID) ([]byte, error) { return c.structuredGet(id) }
				x, e := repPQDecodeRange(&a, raw, get, int64(at), int64(sz), repStructuredParquetLimits())
				mustOK(t, e)
				y, e := repSCParquetRangeTo(c, &b, int64(at), int64(sz))
				mustOK(t, e)
				if x != y || !bytes.Equal(a.Bytes(), b.Bytes()) || !bytes.Equal(a.Bytes(), data[at:at+sz]) {
					t.Fatal("range stats or output changed")
				}
			}
			src.close()
			var wg sync.WaitGroup
			es := make(chan error, 4)
			for k := range 4 {
				wg.Add(1)
				go func(k int) {
					defer wg.Done()
					var out bytes.Buffer
					s := l.s.newRepSource(root.Descs, nil)
					defer s.close()
					c, e := (&repEnv{Src: s, Limits: repProdLimits, Cache: l.s.repCache()}).open(root.Rep)
					if e != nil {
						es <- e
						return
					}
					at := int64((len(data) - 4096) * k / 4)
					_, e = repSCParquetRangeTo(c, &out, at, 4096)
					if e != nil {
						es <- e
						return
					}
					if !bytes.Equal(out.Bytes(), data[at:at+4096]) {
						es <- fmt.Errorf("concurrent Parquet range differs")
					}
				}(k)
			}
			wg.Wait()
			close(es)
			for e := range es {
				mustOK(t, e)
			}
			if got := l.read("shape.parquet", byteRange{0, int64(len(data)) - 1}); !bytes.Equal(got, data) {
				t.Fatal("whole authority proof differs")
			}
		})
	}
}
