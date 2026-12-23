package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Owned scratch adapter: preserve the native sink's Put/Flush/Abort behavior.
// Observe only bytes actually supplied to the sink, and retain nothing on a failed commit.
type ingest84Sink struct {
	inner chunkSink
	facts *ingest84Facts
}

func (s *ingest84Sink) Put(id [32]byte, p []byte) error {
	if e := s.inner.Put(id, p); e != nil {
		return e
	}
	s.facts.feed(p)
	if s.facts.digests[len(s.facts.digests)-1] != id {
		return fmt.Errorf("native chunk differs")
	}
	return nil
}
func (s *ingest84Sink) Flush() error { return s.inner.Flush() }
func (s *ingest84Sink) Abort()       { s.inner.Abort() }
func TestBacklogIngest84Native(t *testing.T) {
	root := os.Getenv("ZEROS3_INGEST84_ROOT")
	files, _ := filepath.Glob(filepath.Join(root, "wholetrace47/corpus", "*.go.txt"))
	slices.Sort(files)
	if len(files) == 0 {
		t.Fatal("actual corpus missing")
	}
	for _, file := range []string{files[0], filepath.Join(root, "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3")} {
		b, e := os.ReadFile(file)
		if e != nil {
			t.Fatal(e)
		}
		for _, pack := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-pack%v", filepath.Base(file), pack), func(t *testing.T) {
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
				facts := newIngest84Facts(int64(len(b)))
				obs := &ingest84Sink{inner: sink, facts: facts}
				at := time.Now()
				ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), sink: obs})
				if e != nil {
					t.Fatal(e)
				}
				sum := sha256.Sum256(b)
				if ing.objSHA256 != sum || ing.size != int64(len(b)) {
					t.Fatal("ingest digest mismatch")
				}
				if _, e = s.commitIngested("b", "key", ing, "application/octet-stream", nil, putCondition{}); e != nil {
					t.Fatal(e)
				}
				elapsed := time.Since(at)
				_, m, e := s.HeadObject("b", "key")
				if e != nil {
					t.Fatal(e)
				}
				if m.ObjectSHA256 != hex.EncodeToString(sum[:]) || len(m.Chunks) != len(facts.digests) {
					t.Fatal("manifest mismatch")
				}
				for i, c := range m.Chunks {
					if c.SHA256 != hex.EncodeToString(facts.digests[i][:]) || c.Length != int64(facts.lengths[i]) {
						t.Fatal("native chunk geometry differs")
					}
				}
				at = time.Now()
				r := s.newAuthObjAt(m)
				sk, fs, l, e := rsDefaultParams().sketchFeaturesAt(r, m.TotalLength, 16)
				r.close()
				reread := time.Since(at)
				a, f, v := facts.finish()
				if e != nil || !slices.Equal(a, sk) || !slices.Equal(f, fs) || v != l {
					t.Fatal("actual stored planner facts differ", e)
				}
				if vr, e := s.Verify(true); e != nil || !vr.OK() {
					t.Fatalf("deep verification: %v %v", e, vr.Issues)
				}
				t.Logf("native pack=%v bytes=%d chunks=%d ingest_observed=%s verified_stored_reread=%s", pack, len(b), len(m.Chunks), elapsed, reread)
			})
		}
	}
}
