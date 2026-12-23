package main

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// Candidate-only: second header sync fails once, no acknowledged operation
// loses data. The native synchronous fallback remains the final authority.
func TestBacklogSeg220CandidateFailure(t *testing.T) {
	old, oldMin := segTargetBytes, segMinSealBytes
	defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
	segTargetBytes, segMinSealBytes = 1<<20, 1<<18
	oldSync := segSync
	var headers atomic.Int64
	segSync = func(f *os.File) error {
		st, e := f.Stat()
		if e != nil {
			return e
		}
		if st.Size() == packHeaderSize && headers.Add(1) == 2 {
			return errors.New("owned test: failed speculative header sync")
		}
		return oldSync(f)
	}
	defer func() { segSync = oldSync }()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 50; i++ {
		if e = seg220Put(s, i, 48<<10); e != nil {
			t.Fatal(e)
		}
	}
	if headers.Load() < 3 {
		t.Fatal("speculative failure not reached")
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	seg220Check(t, s, 50, 48<<10)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}

func TestBacklogSeg220CandidateUnused(t *testing.T) {
	old, oldMin := segTargetBytes, segMinSealBytes
	defer func() { segTargetBytes, segMinSealBytes = old, oldMin }()
	segTargetBytes, segMinSealBytes = 1<<20, 2<<20 // leave active below clean-close seal threshold
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 13; i++ {
		if e = seg220Put(s, i, 48<<10); e != nil {
			t.Fatal(e)
		}
	}
	until := time.Now().Add(2 * time.Second)
	var p string
	for {
		s.segs.mu.Lock()
		if s.segs.prepared != nil && !s.segs.preparing {
			p = s.segs.prepared.path
		}
		s.segs.mu.Unlock()
		if p != "" {
			break
		}
		if time.Now().After(until) {
			t.Fatal("no completed prepared header")
		}
		time.Sleep(time.Millisecond)
	}
	sc, e := scanSegmentFile(p)
	if e != nil || sc.badHdr || sc.valid != packHeaderSize || len(sc.entries) != 0 {
		t.Fatal(e, sc)
	}
	// Not referenced in locator and not a publication.
	for _, pack := range s.packSnap().packs {
		if filepath.Clean(pack.path) == filepath.Clean(p) {
			t.Fatal("unused header published")
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("unused prepare survived clean close", e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	seg220Check(t, s, 13, 48<<10)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
}
