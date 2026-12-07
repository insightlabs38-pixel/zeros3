package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const lr245ALP = 10 // parquet-format ALP; used here only to classify existing pages.

func TestLR245ALPInterop(t *testing.T) {
	for _, name := range []string{"alp_extended.zstd.parquet", "byte_stream_split.zstd.parquet"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile(filepath.Join(os.Getenv("LR245_INPUT"), name))
			mustOK(t, e)
			// Preserve the object bytes even if a producer encoding is unsupported.
			l := newAuthLab(t)
			l.put(name, data)
			l.exact("official Parquet conformance")
			lim := repStructuredParquetLimits()
			lim.Hard = true
			parts := map[repPQID][]byte{}
			raw, _, _, e := repPQEncode(bytes.NewReader(data), int64(len(data)), repPQOptions{Limits: lim, Target: 32 << 10},
				func(_ string, id repPQID, p []byte) error { parts[id] = bytes.Clone(p); return nil })
			if errors.Is(e, repPQErrUnsupported) {
				t.Logf("physical object exact; structured path declined %s: %v", name, e)
				return
			}
			mustOK(t, e)
			rec, e := repPQParseRecipe(raw, lim)
			mustOK(t, e)
			get := func(id repPQID) ([]byte, error) {
				b, ok := parts[id]
				if !ok {
					return nil, fmt.Errorf("missing recipe member %x", id)
				}
				return b, nil
			}
			var out bytes.Buffer
			mustOK(t, repPQDecode(&out, raw, get, lim))
			if !bytes.Equal(data, out.Bytes()) {
				t.Fatal("structured file not byte-identical")
			}
			components, alp, opaque, alpNative, opaqueBytes := 0, 0, 0, 0, int64(0)
			for _, p := range parts {
				components += len(p)
			}
			for _, s := range rec.Segs {
				if s.Page == nil {
					continue
				}
				if s.Page.Enc == lr245ALP {
					alp++
					if s.Kind == repPQSegOpaque {
						opaque++
						opaqueBytes += int64(s.Page.Comp)
					} else {
						alpNative++
					}
				}
				a := max(int64(0), s.Off-2)
				n := min(int64(4096), int64(len(data))-a)
				out.Reset()
				_, e = repPQDecodeRange(&out, raw, get, a, n, lim)
				mustOK(t, e)
				if !bytes.Equal(out.Bytes(), data[a:a+n]) {
					t.Fatalf("exact page-seam replay %d+%d", a, n)
				}
			}
			if name == "alp_extended.zstd.parquet" && alp == 0 {
				t.Fatal("missing official ALP page coverage")
			}
			t.Logf("original_B=%d logical_recipe_and_component_B=%d components=%d alp_pages=%d alp_opaque=%d alp_native=%d alp_opaque_payload_B=%d", len(data), len(raw)+components, len(parts), alp, opaque, alpNative, opaqueBytes)
		})
	}
}
