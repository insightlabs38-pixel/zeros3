package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func copy877(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		r, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		out := filepath.Join(dst, r)
		if d.IsDir() {
			return os.MkdirAll(out, 0700)
		}
		b, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		return os.WriteFile(out, b, 0600)
	})
}
func TestBacklogRecompress877(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_877_ROOT")
	sources := []string{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "elf116-corpus/rg-14.1.1.elf", "elf116-corpus/zstd-1.5.6.tar.gz"}
	var raws [][]byte
	for _, f := range sources {
		b, e := os.ReadFile(filepath.Join(work, f))
		if e != nil {
			t.Fatal(e)
		}
		raws = append(raws, b)
	}
	for _, f := range []int{0, 1} {
		t.Run(fmt.Sprint(f), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			must := func(e error) {
				if e != nil {
					t.Fatal(e)
				}
			}
			must(s.CreateBucket("b"))
			want := map[string][]byte{}
			for i := 0; i < 512; i++ {
				size := 4096 + (i%4)*4096
				if i%5 == 0 {
					size = 128
				}
				b := raws[(f+i%3)%len(raws)]
				at := (i*8191 + f*32901) % (len(b) - size)
				k := fmt.Sprintf("k%04d", i)
				body := b[at : at+size]
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				must(e)
				want[k] = body
			}
			s.sealSegments()
			must(s.Close())
			opt := repackOptions{TargetBytes: 512 << 10, MaxLivePercent: 90, Compress: true, Recompress: true}
			a, e := repackStore(dir, opt)
			must(e)
			t.Logf("first877 family=%d report=%+v", f, a)
			s, e = OpenStore(dir)
			must(e)
			rr, e := s.reachabilityScan(false, nil)
			must(e)
			us := s.packUsagesLive(rr.liveSet())
			mixed, total := 0, 0
			for _, p := range us {
				total++
				if p.CompressedRecs > 0 && p.CompressedRecs < p.Records {
					mixed++
				}
			}
			t.Logf("fixture877 family=%d packs=%d mixed_raw_compressed=%d", f, total, mixed)
			if mixed == 0 {
				t.Fatal("no actual mixed native packs")
			}
			must(s.Close())
			for _, benefit := range []float64{0, .01, .03} {
				cl := t.TempDir()
				must(copy877(dir, cl))
				for rep := 0; rep < 3; rep++ {
					o := opt
					o.MinBenefit = benefit
					st := time.Now()
					r, e := repackStore(cl, o)
					must(e)
					t.Logf("repeat877 family=%d benefit=%.3f rep=%d wall=%s report=%+v", f, benefit, rep, time.Since(st), r)
				}
				q, e := OpenStore(cl)
				must(e)
				for k, w := range want {
					_, sm, e := q.headServed("b", k)
					must(e)
					got, e := q.readServedRange(sm, 0, int64(len(w)))
					if e != nil || !bytes.Equal(got, w) {
						t.Fatal("actual original body", k, e)
					}
				}
				deep, e := q.Verify(true)
				if e != nil || !deep.OK() {
					t.Fatal("native deep", e, deep.Issues)
				}
				pc, rc, pb := q.packTotals()
				t.Logf("final877 family=%d benefit=%.3f packs=%d records=%d physical=%d", f, benefit, pc, rc, pb)
				must(q.Close())
			}
		})
	}
}
