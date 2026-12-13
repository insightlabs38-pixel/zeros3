package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const ma2777ArchiveN = 131072

func ma2777SourceCorpus(t *testing.T, path string) []byte {
	t.Helper()
	d := make([]byte, 0, ma2777ArchiveN*64)
	for i, v := range []string{"7", "8", "9"} {
		raw, e := os.ReadFile(filepath.Join(path, "libarchive-3.8."+v+".tar.gz"))
		mustOK(t, e)
		want := ma2777ArchiveN / 3
		if i < ma2777ArchiveN%3 {
			want++
		}
		at := (i + 1) * 4096
		if at+want*64 > len(raw) {
			t.Fatal("release too short", v, len(raw))
		}
		d = append(d, raw[at:at+want*64]...)
	}
	if len(d) != ma2777ArchiveN*64 {
		t.Fatal("wrong holdout bytes", len(d))
	}
	return d
}

func TestMA2777BuildArchivePacks(t *testing.T) {
	path := os.Getenv("MA2777_ARCHIVES")
	dst := os.Getenv("MA2777_BUILD")
	if path == "" || dst == "" {
		t.Skip("native source-derived seeding only")
	}
	raw := ma2777SourceCorpus(t, path)
	w, e := OpenStore(dst)
	mustOK(t, e)
	defer w.Close()
	for p := 0; p < ma2777ArchiveN; p += 4096 {
		b, e := w.newPackBuilder(tierHot, nil, 4096)
		mustOK(t, e)
		for i := p; i < p+4096; i++ {
			data := raw[i*64 : i*64+64]
			b.Add(sha256.Sum256(data), data)
		}
		staged, entries, e := b.Finish()
		mustOK(t, e)
		_, e = w.publishPackExact(tierHot, staged, entries, &b.sum)
		mustOK(t, e)
	}
	w.locMergeWait()
	st := w.LocatorStats()
	if st.RunRows < ma2777ArchiveN/2 {
		t.Fatal("too few real native persisted rows", st)
	}
	t.Logf("MA2777 seed entries=%d runs=%d persisted=%d sha256=%x", ma2777ArchiveN, st.Runs, st.RunRows, sha256.Sum256(raw))
}

func ma2777ReadSamples(t *testing.T, s *Store, raw []byte, n int) {
	t.Helper()
	for i := 0; i < 512; i++ {
		k := (i*671 + 23) % n
		p := df63Body(k, 64)
		if raw != nil {
			p = raw[k*64 : k*64+64]
		}
		h := sha256.Sum256(p)
		q, e := s.casRead(h)
		if e != nil || !bytes.Equal(p, q) {
			t.Fatal(fmt.Errorf("locate/decode sample %d: %w (%v)", k, e, bytes.Equal(p, q)))
		}
	}
}
