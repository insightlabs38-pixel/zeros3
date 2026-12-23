package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Cost characterization only: closed, owned local journal segments, exact
// source and destination SHA-256 rechecks in both lanes. No handoff activation.
func TestBacklogSeal199CopyCost(t *testing.T) {
	for _, frames := range []int{2048, 8192} {
		t.Run(fmt.Sprint(frames), func(t *testing.T) {
			parent := os.Getenv("ZEROS3_BACKLOG_SEAL199_ROOT")
			dir, e := os.MkdirTemp(parent, "zs-seal199-")
			if e != nil {
				t.Fatal(e)
			}
			defer os.RemoveAll(dir)
			src := filepath.Join(dir, "src")
			s, e := OpenStore(src)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			body := bytes.Repeat([]byte("unchanged record content "), 8)
			for i := 0; i < frames; i++ {
				k := fmt.Sprintf("data/%04d", i%512)
				if _, e = seal199Put(s, "b", k, body, "application/octet-stream", map[string]string{"counter": fmt.Sprint(i)}); e != nil {
					t.Fatal(e)
				}
				if i+1 == frames/2 || i+1 == frames {
					rep, e := s.maintainJournalSeal(1)
					if e != nil || rep.NewSegments == 0 {
						t.Fatalf("seal %v %+v", e, rep)
					}
					t.Logf("frames=%d seal=%+v", i+1, rep)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(src)
			if e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 512; i++ {
				_, m, e := s.headServed("b", fmt.Sprintf("data/%04d", i))
				if e != nil {
					t.Fatal(e)
				}
				b, e := s.readServedRange(m, 0, int64(len(body)))
				if e != nil || !bytes.Equal(body, b) {
					t.Fatal(i, e)
				}
			}
			proof, e := s.Verify(true)
			if e != nil || !proof.OK() {
				t.Fatal(e, proof.Issues)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			files, _, _, e := handoffList(src, false)
			if e != nil {
				t.Fatal(e)
			}
			var segments []handoffFile
			var journal, packBytes int64
			expected := map[string][32]byte{}
			for _, f := range files {
				if f.pack != "" {
					packBytes += f.size
				}
				if strings.HasPrefix(f.rel, "journal/"+journalHistoryDir+"/seg-") && strings.HasSuffix(f.rel, ".zjh") {
					b, e := os.ReadFile(filepath.Join(src, f.rel))
					if e != nil {
						t.Fatal(e)
					}
					expected[f.rel] = sha256.Sum256(b)
					segments = append(segments, f)
					journal += f.size
				}
			}
			if len(segments) < 2 {
				t.Fatal("need multiple real sealed segments", len(segments))
			}
			t.Logf("frames=%d journal_segment_bytes=%d pack_bytes=%d files=%d", frames, journal, packBytes, len(segments))
			for rep := 0; rep < 4; rep++ {
				for _, pre := range []bool{rep%2 == 0, rep%2 != 0} {
					stage := filepath.Join(dir, fmt.Sprintf("stage-%d-%t", rep, pre))
					for _, f := range segments {
						if e = os.MkdirAll(filepath.Dir(filepath.Join(stage, f.rel)), 0755); e != nil {
							t.Fatal(e)
						}
					}
					transfer := func() (HandoffReport, time.Duration) {
						var r HandoffReport
						start := time.Now()
						fs := append([]handoffFile(nil), segments...)
						if e = handoffEach(fs, func(f *handoffFile, buf []byte) error {
							if e := handoffTransfer(src, stage, f, buf, &r); e != nil {
								return e
							}
							if f.sum != expected[f.rel] {
								return fmt.Errorf("source hash mismatch")
							}
							return handoffProve(stage, f, buf, &r)
						}); e != nil {
							t.Fatal(e)
						}
						return r, time.Since(start)
					}
					if pre {
						p, d := transfer()
						t.Logf("frames=%d rep=%d precopy=%s copied=%d verified=%d", frames, rep, d, p.CopiedBytes, p.VerifiedBytes)
					}
					r, d := transfer()
					if r.VerifiedBytes != journal || (!pre && r.CopiedBytes != journal) || (pre && r.ReusedBytes != journal) {
						t.Fatalf("report mismatch %+v", r)
					}
					t.Logf("frames=%d rep=%d pre=%t critical_wall=%s copied=%d reused=%d source_read=%d verified=%d", frames, rep, pre, d, r.CopiedBytes, r.ReusedBytes, r.SourceReadBytes, r.VerifiedBytes)
					if e = os.RemoveAll(stage); e != nil {
						t.Fatal(e)
					}
				}
			}
		})
	}
}

func seal199Put(s *Store, b, k string, body []byte, ctype string, meta map[string]string) (*objectEntry, error) {
	defer s.beginOp()()
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(b, k, ing, ctype, meta, putCondition{})
}
