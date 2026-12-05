package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type ma66IndexTiming struct {
	before         runtime.MemStats
	start          time.Time
	ns             int64
	alloc, objects uint64
	indexN         int
}

func ma66MeasureIndex() (*ma66IndexTiming, func()) {
	m := new(ma66IndexTiming)
	ma66IndexHook = func(old bool, x *rsIndex) {
		if old {
			runtime.ReadMemStats(&m.before)
			m.start = time.Now()
			return
		}
		m.ns += time.Since(m.start).Nanoseconds()
		var b runtime.MemStats
		runtime.ReadMemStats(&b)
		m.alloc += b.TotalAlloc - m.before.TotalAlloc
		m.objects += b.Mallocs - m.before.Mallocs
		m.indexN++
	}
	return m, func() { ma66IndexHook = nil }
}
func ma66NativePlan(t *testing.T, l *authLab, p OptimizePolicy, phase, fam string) (OptimizeReport, [32]byte) {
	mark, off := ma66MeasureIndex()
	defer off()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	start := time.Now()
	r, e := l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, e)
	ns := time.Since(start).Nanoseconds()
	runtime.ReadMemStats(&b)
	off()
	if r.Failed != 0 || r.Discovery == nil || r.Discovery.Features == 0 || mark.indexN != 1 {
		t.Fatalf("region not exercised: %+v index=%d", r.Discovery, mark.indexN)
	}
	norm, e := json.Marshal([]any{r.CDCOnly, r.Current, r.Local, r.Planned, r.Changes, r.Applied, r.Written, r.Failed})
	mustOK(t, e)
	d := sha256.Sum256(norm)
	g := r.Discovery
	h, m, o, x := 0, 0, 0, 0
	if r.Reuse != nil {
		h = r.Reuse.FeatureHits
		m = r.Reuse.ShortlistHits
		o = r.Reuse.OptionHits
		x = r.Reuse.Written
	}
	t.Logf("MA66NATIVE family=%s phase=%s n=%d features=%d index_B=%d index_alloc_B=%d index_allocs=%d index_ns=%d extract_ns=%d rank_ns=%d verify_ns=%d whole_ns=%d alloc_B=%d allocs=%d verified=%d singles=%d multi=%d multigain=%d encodes=%d evals=%d changes=%d featurehits=%d optionhits=%d shortlisthits=%d cachewrites=%d plan=%x", fam, phase, g.Contents, g.Features, g.IndexBytes, mark.alloc, mark.objects, mark.ns, int64(g.ExtractSeconds*1e9), int64(g.RankSeconds*1e9), int64(g.VerifySeconds*1e9), ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, g.Verified, g.Singles, g.Multi, g.MultiGain, r.Encodes, r.Evals, len(r.Changes), h, o, m, x, d)
	return r, d
}

func TestMA66NativeRegion(t *testing.T) {
	fam, root := os.Getenv("MA66_FAMILY"), os.Getenv("MA66_FIXTURES")
	var l *authLab
	if fam == "" || fam == "df32" {
		fam = "df32"
		l = df32Lab(t)
	} else {
		if root == "" {
			t.Skip("explicit scratch fixture root needed")
		}
		switch fam {
		case "text-wide", "ladder-wide", "binary-wide":
		default:
			t.Fatal("unknown generated fixture")
		}
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, fam))))
		l.open()
		defer l.close()
	}
	warm := os.Getenv("MA66_WARM") == "1"
	if !warm {
		t.Setenv("ZEROS3_PLAN_CACHE", "off")
	}
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"})
	_, d := ma66NativePlan(t, l, p, "cold", fam)
	if warm {
		l.close()
		l.open()
		w, want := ma66NativePlan(t, l, p, "warm", fam)
		if want != d || w.Reuse == nil || w.Reuse.FeatureHits == 0 || w.Reuse.ShortlistHits == 0 || w.Reuse.Written != 0 {
			t.Fatalf("warm changed normalized plan/hit behavior %+v %x/%x", w.Reuse, d, want)
		}
	}
	if fam != "df32" || os.Getenv("MA66_APPLY") != "1" {
		return
	}
	p.Apply = true
	got, err := l.s.AuthorityOptimize(t.Context(), p)
	mustOK(t, err)
	if got.Failed != 0 || got.Applied == 0 {
		t.Fatal("plan application did not exercise changed records")
	}
	l.exact("applied")
	l.verifyOK("applied")
	l.close()
	l.open()
	l.exact("reopened")
	l.verifyOK("reopened")
	files, err := l.s.authFiles()
	mustOK(t, err)
	h := sha256.New()
	for _, x := range files {
		r, e := l.s.authLoad(x)
		mustOK(t, e)
		if r != nil {
			q, e := r.marshal()
			mustOK(t, e)
			h.Write(binary.AppendUvarint(nil, uint64(len(q))))
			h.Write(q)
		}
	}
	if bytes.Equal(h.Sum(nil), sha256.New().Sum(nil)) {
		t.Fatal("record set empty")
	}
	t.Logf("MA66APPLY published=%d records=%d bytes=%d exact=%x", got.Applied, len(files), got.Written, h.Sum(nil))
}
