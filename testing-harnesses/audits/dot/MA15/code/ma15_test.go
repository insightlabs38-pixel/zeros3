package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

var ma15Last int
var ma15Table digestTable
var ma15RR reachabilityResult
var ma15GC GCResult
var ma15Verify VerifyResult
var ma15Failures []chunkFailure

func ma15Store(t testing.TB) *Store {
	t.Helper()
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func ma15FixedDigest(i int) [32]byte { return sha256.Sum256([]byte(strconv.Itoa(i))) }

func ma15DigestBase(n, size int) *digestTable {
	v := newDigestTable(n)
	v.seed = 58071
	for i := range size {
		v.put(ma15FixedDigest(i), int64(i))
	}
	return v
}

func BenchmarkMA15Digest(b *testing.B) {
	for _, c := range []struct {
		name         string
		n, tall, key int
		add          bool
	}{
		{"half-duplicate-add", 32768, 32768, 19, true},
		{"half-duplicate-put", 32768, 32768, 19, false},
		{"below-half-hit", 32768, 32000, 19, false},
		{"half-new", 32768, 32768, 40000, true},
	} {
		orig := ma15DigestBase(c.n, c.tall)
		key := ma15FixedDigest(c.key)
		b.Run(c.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				copy := *orig
				if c.add {
					ma15Last, _ = copy.add(key, int64(c.key))
				} else {
					copy.put(key, int64(c.key))
				}
				ma15Table = copy
			}
		})
	}
}

func ma15Loose(t testing.TB, s *Store, n int) *digestTable {
	t.Helper()
	out := newDigestTable(n)
	for i := range n {
		data := []byte(fmt.Sprintf("ma15 scratch file %08d", i))
		h := sha256.Sum256(data)
		path := s.chunkPath(h)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		out.put(h, int64(len(data)))
	}
	return out
}

func BenchmarkMA15Chunks(b *testing.B) {
	for _, n := range []int{64, 2048, 8192} {
		s := ma15Store(b)
		q := ma15Loose(b, s, n)
		for _, deep := range []bool{false, true} {
			if deep && n == 8192 {
				continue
			}
			b.Run(fmt.Sprintf("%d/deep-%t", n, deep), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					ma15Failures = s.checkChunksParallel(q, deep)
				}
				if len(ma15Failures) != 0 {
					b.Fatal(ma15Failures)
				}
			})
		}
	}
}

func BenchmarkMA15DryRun(b *testing.B) {
	for _, n := range []int{64, 4096, 12000} {
		s := ma15Store(b)
		ma15Loose(b, s, n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			var e error
			for b.Loop() {
				ma15GC, e = s.gcOffline(false)
				if e != nil {
					b.Fatal(e)
				}
			}
			if ma15GC.ChunksUnreachable != n || ma15GC.ChunksDeleted != 0 {
				b.Fatal(ma15GC)
			}
		})
	}
}

func ma15Parts(t testing.TB, n int) (*Store, []chunkRef) {
	t.Helper()
	s := ma15Store(t)
	err := s.CreateBucket("audit")
	if err != nil {
		t.Fatal(err)
	}
	live := ma15Loose(t, s, 11)
	refs := make([]chunkRef, n)
	for i := range refs {
		k := i % len(live.keys)
		refs[i] = chunkRef{SHA256: hex.EncodeToString(live.keys[k][:]), Length: live.lens[k]}
	}
	s.mu.Lock()
	s.uploads["fixture"] = &multipartUpload{uploadID: "fixture", bucket: "audit", key: "object", parts: map[int]*multipartPart{1: {partNumber: 1, chunks: refs}}}
	s.mu.Unlock()
	return s, refs
}

func BenchmarkMA15Parts(b *testing.B) {
	for _, n := range []int{1, 1024, 32768} {
		s, _ := ma15Parts(b, n)
		for _, obs := range []bool{false, true} {
			b.Run(fmt.Sprintf("%d/observer-%t", n, obs), func(b *testing.B) {
				v := reachOpts{}
				if obs {
					v.obs = func(_ rootScope, _, _ string, refs []chunkRef) { ma15Last = len(refs) }
				}
				b.ReportAllocs()
				for b.Loop() {
					var e error
					ma15RR, e = s.reachabilityScanOpts(v)
					if e != nil {
						b.Fatal(e)
					}
				}
				if !ma15RR.OK() || ma15RR.MultipartRootCount != 1 {
					b.Fatal(ma15RR.Issues)
				}
			})
		}
	}
}

func ma15NativeRoots(t testing.TB, n int) *Store {
	t.Helper()
	s := ma15Store(t)
	if err := s.CreateBucket("audit"); err != nil {
		t.Fatal(err)
	}
	for i := range n {
		rounds := 1
		if i%3 == 0 {
			rounds = 2
		}
		for j := range rounds {
			body := []byte(fmt.Sprintf("exact durable local content bucket-%d epoch-%d", i%33, j))
			ing, err := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
			if err != nil {
				t.Fatal(err)
			}
			if _, err = s.commitIngested("audit", fmt.Sprintf("object-%07d", i), ing, "text/plain", nil, putCondition{}); err != nil {
				t.Fatal(err)
			}
		}
	}
	return s
}

func BenchmarkMA15Subjects(b *testing.B) {
	for _, n := range []int{64, 768} {
		s := ma15NativeRoots(b, n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var e error
				ma15RR, e = s.reachabilityScan(false, nil)
				if e != nil {
					b.Fatal(e)
				}
			}
			if !ma15RR.OK() || ma15RR.CurrentRootCount != n {
				b.Fatal(ma15RR.Issues)
			}
		})
	}
}

func BenchmarkMA15Healthy(b *testing.B) {
	for _, n := range []int{32, 512} {
		s := ma15NativeRoots(b, n)
		rr, e := s.reachabilityScanOpts(reachOpts{deep: true, keepManifests: true})
		if e != nil || !rr.OK() {
			b.Fatal(e, rr.Issues)
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				v := VerifyResult{}
				s.verifyWholeObjects(&rr, &v)
				ma15Verify = v
			}
			if len(ma15Verify.Issues) != 0 {
				b.Fatal(ma15Verify.Issues)
			}
		})
	}
}

func TestMA15Digest(t *testing.T) {
	v := ma15DigestBase(128, 128)
	for i := range 128 {
		if pos, fresh := v.add(ma15FixedDigest(i), int64(i+100)); pos != i || fresh || v.lens[i] != int64(i) {
			t.Fatal("add changed an old row", i)
		}
		v.put(ma15FixedDigest(i), int64(i+200))
		if pos := v.find(ma15FixedDigest(i)); pos != i || v.lens[i] != int64(i+200) {
			t.Fatal("put did not preserve row and replace length", i)
		}
	}
	for i := 128; i < 314; i++ {
		if idx, fresh := v.add(ma15FixedDigest(i), int64(i)); idx != i || !fresh {
			t.Fatal("distinct digest missing", i)
		}
	}
	for i := range 314 {
		if got := v.find(ma15FixedDigest(i)); got != i {
			t.Fatal("lookup drift", i, got)
		}
	}
}

func TestMA15Parts(t *testing.T) {
	s, refs := ma15Parts(t, 2049)
	k := 0
	a, e := s.reachabilityScanOpts(reachOpts{obs: func(scope rootScope, bucket, key string, in []chunkRef) {
		if scope != scopeMultipart || bucket != "audit" || key != "object" || len(in) != len(refs) {
			t.Fatal("observer contract")
		}
		for i, r := range in {
			if r != refs[i] {
				t.Fatal("ref order", i)
			}
		}
		value := in[0]
		in[0] = chunkRef{} // synthetic observer ownership: should not alias the root
		if refs[0] != value {
			t.Fatal("overwrote pinned references")
		}
		k++
	}})
	if e != nil || !a.OK() || k != 1 || a.ChunksChecked != 11 || a.MultipartRootCount != 1 {
		t.Fatal(e, k, a.Issues)
	}
	b, e := s.reachabilityScan(false, nil)
	if e != nil || !b.OK() || b.ChunksChecked != a.ChunksChecked {
		t.Fatal(e, b.Issues)
	}
}

func TestMA15LivingAndOrphans(t *testing.T) {
	s := ma15NativeRoots(t, 12)
	loose := ma15Loose(t, s, 123)
	a, e := s.Verify(true)
	if e != nil || !a.OK() || a.UnreachableChunks != loose.len() || a.CurrentRootCount != 12 || a.HistoricalRootCount != 4 {
		t.Fatal(e, a.Issues, a.UnreachableChunks, a.HistoricalRootCount)
	}
	g, e := s.gcOffline(false)
	if e != nil || !g.LiveSetOK || g.ChunksUnreachable != loose.len() || g.ChunksDeleted != 0 || g.Applied {
		t.Fatal(e, g)
	}
	for _, sum := range loose.keys {
		if _, e := os.Stat(s.chunkPath(sum)); e != nil {
			t.Fatal(e)
		}
	}
}
