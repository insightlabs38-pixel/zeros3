package main

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type ma88PayloadRead struct {
	*bytes.Reader
	off   int64
	width int
	fill  bool
}

func (r ma88PayloadRead) ReadAt(p []byte, off int64) (int, error) {
	if off == r.off && len(p) == r.width {
		if r.fill {
			clear(p)
			return len(p), nil
		}
		return 0, io.EOF
	}
	return r.Reader.ReadAt(p, off)
}
func TestMA88CacheOwnership(t *testing.T) {
	raw := ma88Asset(t, "dd_zstd.parquet")
	for _, mode := range []string{"same", "short", "different"} {
		t.Run(mode, func(t *testing.T) {
			r := bytes.NewReader(raw)
			f, e := repPQOpen(r, int64(len(raw)), repPQLimits{})
			if e != nil {
				t.Fatal(e)
			}
			a := repPQNewAnalyzer(r, f, repPQLimits{})
			var plan *repPQChunkPlan
			var col *repPQChunk
			for i := range f.RowGroups[0].Chunks {
				col = &f.RowGroups[0].Chunks[i]
				if col.Codec != repPQCodecZstd {
					continue
				}
				plan, e = a.Chunk(col, nil, nil)
				if e == nil && !plan.Opaque && len(plan.retainedPage) > 0 {
					break
				}
			}
			if e != nil || plan == nil || len(plan.retainedPage) == 0 {
				t.Fatalf("no eligible verified page: %v", e)
			}
			if plan.cachedBytes > repPQTrialPageBytes || len(plan.retainedPage) > repPQTrialPageCount {
				t.Fatal("exceeded retained cap")
			}
			pp := plan.Pages[0].Page
			if mode != "same" {
				a.R = ma88PayloadRead{r, pp.PayloadOff(), int(pp.Comp), mode == "different"}
			}
			n := 0
			_, e = a.Chunk(col, plan, &repPQsink{page: func(int, *repPQPageInfo, []byte, repPQCompRec, []byte) error { n++; return nil }})
			switch mode {
			case "same":
				if e != nil || n != len(plan.Pages) {
					t.Fatal("same source rejected", n, e)
				}
			case "short":
				if !errors.Is(e, io.ErrUnexpectedEOF) || n != 0 {
					t.Fatal("short fresh read leaked cache", n, e)
				}
			case "different":
				if e == nil || n != 0 {
					t.Fatal("different fresh page leaked cache", n, e)
				}
			}
			if len(plan.retainedPage) != 0 || plan.cachedBytes != 0 {
				t.Fatal("cache escaped chunk lifetime")
			}
		})
	}
}
