package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

type cdfPlanOracle5318 struct {
	Label, Old, Target string
	TargetSHA          string `json:"target_sha"`
	NamedBytes         int64  `json:"named_bytes"`
	LiteralBytes       int64  `json:"literal_bytes"`
	Merged             []struct {
		Kind                   string
		Target, Source, Length int64
	}
}

func TestCDFRevisionPlanActual5318(t *testing.T) {
	b, e := os.ReadFile(filepath.Join(os.Getenv("ZS_CDF_ROOT5293"), "studies/5306/out/plan.json"))
	must5293(t, e)
	var rows []cdfPlanOracle5318
	must5293(t, json.Unmarshal(b, &rows))
	for _, x := range rows {
		a, e := os.Open(filepath.Join("/tmp/zs-cdf5306", x.Old))
		must5293(t, e)
		defer a.Close()
		b, e := os.Open(filepath.Join("/tmp/zs-cdf5306", x.Target))
		must5293(t, e)
		defer b.Close()
		as, e := a.Stat()
		must5293(t, e)
		bs, e := b.Stat()
		must5293(t, e)
		p, e := CDFPlanRevision(context.Background(), a, b, as.Size(), bs.Size(), 16<<20, 64)
		must5293(t, e)
		if p.Fallback || p.NamedBytes != x.NamedBytes || p.LiteralBytes != x.LiteralBytes || len(p.Spans) != len(x.Merged) {
			t.Fatal("plan", x.Label, p, x.NamedBytes, x.LiteralBytes)
		}
		h := sha256.New()
		var cursor int64
		for i, s := range p.Spans {
			w := x.Merged[i]
			if s.Target != cursor || s.Target != w.Target || s.Length != w.Length || s.Named != (w.Kind == "named") || s.Named && s.Source != w.Source {
				t.Fatal("span", s, w)
			}
			var r io.ReaderAt = b
			off := s.Target
			if s.Named {
				r = a
				off = s.Source
			}
			n, e := io.Copy(h, io.NewSectionReader(r, off, s.Length))
			must5293(t, e)
			if n != s.Length {
				t.Fatal("length")
			}
			cursor += n
		}
		if cursor != bs.Size() || fmt.Sprintf("%x", h.Sum(nil)) != x.TargetSHA {
			t.Fatal("exact plan replay")
		}
		fb, e := CDFPlanRevision(context.Background(), a, b, as.Size(), bs.Size(), 16<<20, 1)
		must5293(t, e)
		if !fb.Fallback || fb.NamedBytes != 0 || fb.LiteralBytes != bs.Size() || len(fb.Spans) != 1 {
			t.Fatal("bounded fallback")
		}
		t.Logf("%s named=%d literal=%d spans=%d compared=%d", x.Label, p.NamedBytes, p.LiteralBytes, len(p.Spans), p.ComparedBytes)
	}
}
