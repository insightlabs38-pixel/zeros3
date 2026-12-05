package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func lr34Versions() [][]byte {
	v := [][]byte{genRandomBytes(1180, 512<<10)}
	for i := uint64(1); i <= 7; i++ {
		v = append(v, authVersion(v[len(v)-1], 1180+i))
	}
	return v
}

func TestLR34PrepareWide(t *testing.T) {
	dst := os.Getenv("LR34_PREPARE_WIDE")
	if dst == "" {
		t.Skip("fixture preparation only")
	}
	g1CDCSpecific(t, "cdcbaseline")
	b9Grouped(t, 64<<10)
	l, hist := ma50RebaseLab(t, true, lr34Versions())
	for i := range 512 {
		key := fmt.Sprintf("unrelated/f%04d", i)
		data := make([]byte, 8<<10)
		for j := 0; j < len(data); j += 32 {
			var input [16]byte
			binary.LittleEndian.PutUint64(input[:8], uint64(i))
			binary.LittleEndian.PutUint64(input[8:], uint64(j))
			h := sha256.Sum256(input[:])
			copy(data[j:], h[:])
		}
		_, e := l.s.PutObject("b", key, data, "application/octet-stream", nil)
		mustOK(t, e)
		m := l.man(key)
		mustOK(t, l.s.authEnsurePin(&authObj{sha: sha256.Sum256(data), man: m}))
	}
	st, e := l.s.AuthorityStatus()
	mustOK(t, e)
	if st.Records < 512 {
		t.Fatalf("wide fixture has %d records", st.Records)
	}
	l.verifyOK("wide dependency ownership fixture")
	roots := make(map[string][32]byte)
	for k, v := range hist {
		roots[k] = sha256.Sum256(v)
	}
	d, e := json.Marshal(roots)
	mustOK(t, e)
	l.close()
	ma50CloneStore(t, l.dir, filepath.Join(dst, "group-true"))
	mustOK(t, os.WriteFile(filepath.Join(dst, "group-true-roots.json"), d, 0600))
	t.Logf("LR34FIXTURE bodies=%d checked-roots=%d", st.Records, len(hist))
}
func TestLR34WidePlan(t *testing.T) {
	if os.Getenv("MA50_CLONE_REBASE") == "" {
		t.Skip("requires the identical wide persisted fixture")
	}
	g1CDCSpecific(t, "cdcbaseline")
	b9Grouped(t, 64<<10)
	l, _ := ma50RebaseLab(t, true, lr34Versions())
	st, e := l.s.AuthorityStatus()
	mustOK(t, e)
	if st.Records < 512 {
		t.Fatal("expected wide authoritative fixture")
	}
	r, e := l.s.authorityRebase(context.Background(), "b", "series", false, 0, 12)
	mustOK(t, e)
	if r.Targets == 0 {
		t.Fatalf("did not reach native rebase scope: %+v", r)
	}
	r.Elapsed = 0
	d, e := json.Marshal(r)
	mustOK(t, e)
	t.Logf("LR34WIDE bodies=%d targets=%d plan=%x wire=%s", st.Records, r.Targets, sha256.Sum256(d), d)
}
func BenchmarkLR34NativeRebase(b *testing.B) {
	if authCommitHook != nil {
		g1Exempt.Store(true)
		b.Cleanup(func() { g1Exempt.Store(false) })
	}
	b9Grouped(b, 64<<10)
	src := os.Getenv("LR34_NATIVE_FIXTURE")
	if src == "" {
		b.Skip("fixture required")
	}
	n, e := os.Stat(filepath.Join(src, "group-true"))
	if e != nil || !n.IsDir() {
		b.Fatalf("native fixture missing %v", e)
	}
	// The full benchmark is read-only: no apply and no cloning or compaction within the timed process.
	s, e := OpenStore(filepath.Join(src, "group-true"))
	if e != nil {
		b.Fatal(e)
	}
	defer s.Close()
	b.ReportAllocs()
	for b.Loop() {
		r, e := s.authorityRebase(context.Background(), "b", "series", false, 0, 12)
		if e != nil || r.Targets == 0 {
			b.Fatalf("native candidate failed: %+v %v", r, e)
		}
	}
}
