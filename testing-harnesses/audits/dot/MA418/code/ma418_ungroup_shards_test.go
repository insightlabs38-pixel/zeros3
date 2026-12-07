package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"os"
	"slices"
	"testing"
	"time"
)

func ma418Store(t *testing.T, n int) (*authLab, map[[32]byte][]byte, int) {
	t.Helper()
	l := newAuthLab(t)
	if e := l.s.ensureFeature(agFeature); e != nil {
		t.Fatal(e)
	}
	refs := map[[32]byte][]byte{}
	shards := map[string]bool{}
	var frames [][]byte
	batch := l.s.newCASBatch()
	defer batch.Abort()
	for i := range n {
		data := b7Rand(uint64(41801+i), 1024)
		sum := sha256.Sum256(data)
		if _, e := batch.Add(data); e != nil {
			t.Fatal(e)
		}
		r := &authRecord{SHA: sum, Size: int64(len(data)), Gen: 1, Form: authFormPin, Pieces: []authPiece{{SHA: sum, Len: int64(len(data))}}}
		got, e := r.marshal()
		if e != nil {
			t.Fatal(e)
		}
		refs[sum] = got
		frames = append(frames, agFrame(agRecordFrame, got))
		shards[l.s.authShardDir(sum)] = true
	}
	if e := batch.Flush(); e != nil {
		t.Fatal(e)
	}
	if e := l.s.agAppend(frames, nil); e != nil {
		t.Fatal(e)
	}
	return l, refs, len(shards)
}

func TestMA418UngroupDurableShards(t *testing.T) {
	orig := ma418DirSync
	t.Cleanup(func() { ma418DirSync = orig })
	for _, n := range []int{24, 1024} {
		for _, newer := range []bool{false, true, true, false, false, true} {
			l, expect, shards := ma418Store(t, n)
			var count int
			ma418DirSync = func(p string) error { count++; return syncDir(p) }
			trial := l.s.ma418Original
			if newer {
				trial = l.s.agUngroup
			}
			begin := time.Now()
			got, e := trial()
			elapsed := time.Since(begin)
			if e != nil || got != n {
				t.Fatal("ungroup result", got, e)
			}
			expected := n + 2
			if newer {
				expected = shards + 3
			}
			if count != expected {
				t.Fatalf("syncs %d want %d", count, expected)
			}
			if slices.Contains(l.s.format.Features, agFeature) {
				t.Fatal("feature remains")
			}
			l.offline(func() {})
			for sum, b := range expect {
				r, e := l.s.authLoad(sum)
				if e != nil || r == nil {
					t.Fatal(e, "missing record", sum)
				}
				a, e := r.marshal()
				if e != nil || !bytes.Equal(a, b) {
					t.Fatal(e, "record differs")
				}
			}
			t.Logf("MA418 records %d shards %d batched %t durable_dir_syncs %d elapsed_us %d", n, shards, newer, count, elapsed.Microseconds())
		}
	}
	for _, parentOnly := range []bool{false, true} {
		l, expect, _ := ma418Store(t, 64)
		didFail := errors.New("injected shard sync failure")
		ma418DirSync = func(path string) error {
			if !parentOnly || path == l.s.authDir() {
				return didFail
			}
			return syncDir(path)
		}
		if _, e := l.s.agUngroup(); !errors.Is(e, didFail) {
			t.Fatal("shard error absent", e)
		}
		if !slices.Contains(l.s.format.Features, agFeature) {
			t.Fatal("group feature removed before shard syncs")
		}
		if _, e := os.Stat(l.s.agPath(1)); e != nil {
			t.Fatal("group deleted on failure", e)
		}
		for sum := range expect {
			if r, e := l.s.authLoad(sum); e != nil || r == nil {
				t.Fatal(e, "lost grouped record")
			}
		}
	}

}
