package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

// In ordinary fresh ingest, native chunks already exist; do not spend CPU
// on prices the planner can read from existing CAS. The committed manifest
// supplies the matching chunk hashes, and all existing ingest proofs remain.
type ingest84AdvisorySink struct {
	inner chunkSink
	facts *ingest84Facts
}

func (s *ingest84AdvisorySink) Put(id [32]byte, b []byte) error {
	if e := s.inner.Put(id, b); e != nil {
		return e
	}
	s.facts.feedSketch(b)
	s.facts.digests = append(s.facts.digests, id)
	s.facts.lengths = append(s.facts.lengths, len(b))
	return nil
}
func (s *ingest84AdvisorySink) Abort()       { s.inner.Abort() }
func (s *ingest84AdvisorySink) Flush() error { return s.inner.Flush() }
func ingest84CPU() time.Duration {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Sec+r.Stime.Sec)*time.Second + time.Duration(r.Utime.Usec+r.Stime.Usec)*time.Microsecond
}

type ingest84ReadCount struct {
	r     *authObjAt
	bytes int64
}

func (r *ingest84ReadCount) ReadAt(p []byte, o int64) (int, error) {
	n, e := r.r.ReadAt(p, o)
	r.bytes += int64(n)
	return n, e
}
func TestBacklogIngest84Economics(t *testing.T) {
	root := os.Getenv("ZEROS3_INGEST84_ROOT")
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	if len(files) == 0 {
		t.Fatal("actual corpus missing")
	}
	panel := []string{files[0], filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3")}
	if x := os.Getenv("ZEROS3_INGEST84_PANEL"); x != "" {
		panel = strings.Split(x, ":")
	}
	for _, file := range panel {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		for _, pack := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-pack%v", filepath.Base(file), pack), func(t *testing.T) {
				for trial := 0; trial < 3; trial++ {
					for j := 0; j < 2; j++ {
						arm := (trial + j) % 2
						t.Run(fmt.Sprintf("trial%d-arm%d", trial, arm), func(t *testing.T) {
							s, e := OpenStore(t.TempDir())
							if e != nil {
								t.Fatal(e)
							}
							defer s.Close()
							if e = s.CreateBucket("b"); e != nil {
								t.Fatal(e)
							}
							var sink chunkSink = looseSink{s.newCASBatch()}
							if pack {
								sink.Abort()
								p := s.newPackSink(int64(len(b)))
								p.stream = int64(len(b))
								sink = p
							}
							var f *ingest84Facts
							if arm == 1 {
								f = newIngest84Facts(int64(len(b)))
								sink = &ingest84AdvisorySink{inner: sink, facts: f}
							}
							runtime.GC()
							var a, z runtime.MemStats
							runtime.ReadMemStats(&a)
							at, cpu := time.Now(), ingest84CPU()
							ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), sink: sink})
							if e != nil {
								t.Fatal(e)
							}
							sum := sha256.Sum256(b)
							if ing.objSHA256 != sum {
								t.Fatal("native ingest digest mismatch")
							}
							if _, e = s.commitIngested("b", "key", ing, "application/octet-stream", nil, putCondition{}); e != nil {
								t.Fatal(e)
							}
							iw, ic := time.Since(at), ingest84CPU()-cpu
							runtime.ReadMemStats(&z)
							_, m, e := s.HeadObject("b", "key")
							if e != nil || m.ObjectSHA256 != hex.EncodeToString(sum[:]) {
								t.Fatal("manifest", e)
							}
							if arm == 1 {
								if len(m.Chunks) != len(f.digests) {
									t.Fatal("chunk count")
								}
								for i, c := range m.Chunks {
									if c.SHA256 != hex.EncodeToString(f.digests[i][:]) || c.Length != int64(f.lengths[i]) {
										t.Fatal("committed chunk digest differs")
									}
								}
							}
							at, cpu = time.Now(), ingest84CPU()
							r := s.newAuthObjAt(m)
							rc := &ingest84ReadCount{r: r}
							sk, fs, l, e := rsDefaultParams().sketchFeaturesAt(rc, m.TotalLength, 16)
							r.close()
							rw, rr := time.Since(at), ingest84CPU()-cpu
							if e != nil {
								t.Fatal(e)
							}
							e84 := rgFeatEntry{sk: sk, feats: fs, lvl: l, region: true}
							raw := e84.encode()
							back, ok := decodeRGFeatEntry(raw)
							if !ok || !slices.Equal(back.sk, sk) || !slices.Equal(back.feats, fs) || back.lvl != l {
								t.Fatal("native feature encoding differs")
							}
							var z84 bytes.Buffer
							cw, _ := flate.NewWriter(&z84, flate.BestSpeed)
							cw.Write(raw)
							cw.Close()
							if arm == 0 && trial == 0 {
								t.Logf("native F payload bytes=%d raw=%d deflate_model=%d planner_streaming=%v", len(b), len(raw), z84.Len(), int64(len(b)) > authWindowMin)
							}
							if arm == 1 {
								a, f, lvl := f.finish()
								if !slices.Equal(a, sk) || !slices.Equal(f, fs) || lvl != l {
									t.Fatal("stored features differ")
								}
							}
							if v, e := s.Verify(true); e != nil || !v.OK() {
								t.Fatalf("verify: %v %v", e, v.Issues)
							}
							t.Logf("native_paired trial=%d arm=%d pack=%v bytes=%d chunks=%d ingest_wall=%s ingest_cpu=%s ingest_alloc=%d later_read_wall=%s later_read_cpu=%s later_logical_read=%d", trial, arm, pack, len(b), len(m.Chunks), iw, ic, z.TotalAlloc-a.TotalAlloc, rw, rr, rc.bytes)
						})
					}
				}
			})
		}
	}
}
