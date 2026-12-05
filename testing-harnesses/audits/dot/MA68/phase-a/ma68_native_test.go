package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

var ma68TailBytes, ma68TailCalls atomic.Int64
var ma68OnCompact func([][]byte)

func ma68ReadTail(f *os.File, off, n int64) ([]byte, error) {
	b, e := io.ReadAll(io.NewSectionReader(f, off, n))
	ma68TailBytes.Add(int64(len(b)))
	ma68TailCalls.Add(1)
	return b, e
}
func ma68CompactProbe(frames [][]byte) {
	if ma68OnCompact != nil {
		ma68OnCompact(frames)
	}
}
func ma68OK(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func ma68Store(t testing.TB, target int64) *Store {
	t.Helper()
	old, wanted := agTargetBytes, agWanted
	agTargetBytes, agWanted = target, true
	t.Cleanup(func() { agTargetBytes, agWanted = old, wanted })
	s, e := OpenStore(t.TempDir())
	ma68OK(t, e)
	t.Cleanup(func() { s.Close() })
	ma68OK(t, s.ensureFeature(agFeature))
	return s
}
func ma68SHA(i int) [32]byte { return sha256.Sum256([]byte(fmt.Sprintf("ma68-%08d", i))) }
func ma68Record(t testing.TB, i, parts int, gen uint64) []byte {
	t.Helper()
	r := &authRecord{SHA: ma68SHA(i), Gen: gen, Size: int64(128 * parts), Form: authFormPin}
	for k := 0; k < parts; k++ {
		r.Pieces = append(r.Pieces, authPiece{SHA: ma68SHA(107 + i*31 + k), Len: 128})
	}
	b, e := r.marshal()
	ma68OK(t, e)
	return agFrame(agRecordFrame, b)
}
func ma68Frames(t testing.TB, count, parts int, gen uint64) [][]byte {
	r := make([][]byte, 0, count)
	for i := 0; i < count; i++ {
		r = append(r, ma68Record(t, i, parts+i%3, gen))
	}
	return r
}
func ma68Verify(t testing.TB, s *Store, frames [][]byte) [32]byte {
	t.Helper()
	h := sha256.New()
	for i, fr := range frames {
		_, p, _, _ := agParse(fr)
		got, known, e := s.agLoadRecord(ma68SHA(i))
		ma68OK(t, e)
		if !known || !bytes.Equal(got, p) {
			t.Fatalf("group record %d differs, found=%t want %d actual %d", i, known, len(p), len(got))
		}
		h.Write(got)
	}
	return [32]byte(h.Sum(nil))
}
func TestMA68ExternalTail(t *testing.T) {
	s := ma68Store(t, 2<<20)
	seed := ma68Frames(t, 1600, 11, 1)
	ma68OK(t, s.agAppend(seed, nil))
	other, e := OpenStoreShared(s.root)
	ma68OK(t, e)
	defer other.Close()
	ma68OK(t, other.agRefresh())
	g := other.auth.ag.groups[other.auth.ag.last]
	base := g.end
	if base < 500<<10 || base > 2<<20 {
		t.Fatalf("unexpected active prefix %d", base)
	}
	ma68TailBytes.Store(0)
	ma68TailCalls.Store(0)
	var appended int64
	const edits = 32
	for i := 0; i < edits; i++ {
		fr := ma68Record(t, i, 1+i%2, 2)
		ma68OK(t, s.agAppend([][]byte{fr}, nil))
		seed[i] = fr
		appended += int64(len(fr))
		got, known, e := other.agLoadRecord(ma68SHA(i))
		ma68OK(t, e)
		_, p, _, check := agParse(fr)
		if !check || !known || !bytes.Equal(got, p) {
			t.Fatal("committed tail not seen")
		}
	}
	calls, read := ma68TailCalls.Load(), ma68TailBytes.Load()
	t.Logf("tail prefix_B=%d edited=%d appended_B=%d read_B=%d reads=%d", base, edits, appended, read, calls)
	if os.Getenv("MA68_EXPECT_TAIL") == "1" && (read != appended || calls != edits) {
		t.Fatal("tail read did not stay on committed suffix")
	}
	ra := ma68Verify(t, other, seed)
	reopened, e := OpenStoreShared(s.root)
	ma68OK(t, e)
	defer reopened.Close()
	rb := ma68Verify(t, reopened, seed)
	if ra != rb {
		t.Fatal("warm and cold record order differ")
	}
	t.Logf("record_fingerprint=%x", ra)
}
func ma68Heap(t testing.TB, key string, frames [][]byte) uint64 {
	t.Helper()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	runtime.KeepAlive(frames)
	return m.HeapAlloc
}
func TestMA68CompactionRetention(t *testing.T) {
	for _, stride := range []int{2, 17, 64} {
		t.Run(fmt.Sprint(stride), func(t *testing.T) {
			s := ma68Store(t, 64<<10)
			fr := ma68Frames(t, 1800, 10, 1)
			ma68OK(t, s.agAppend(fr, nil))
			edits := make([][]byte, 0, len(fr))
			for i := range fr {
				if i%stride == 0 {
					continue
				}
				rec := ma68Record(t, i, 8, 2)
				edits = append(edits, rec)
				fr[i] = rec
			}
			ma68OK(t, s.agAppend(edits, nil))
			pre := ma68Heap(t, "pre", fr)
			seen := false
			ma68OnCompact = func(buf [][]byte) {
				seen = true
				total := 0
				for _, x := range buf {
					total += len(x)
				}
				h := ma68Heap(t, "in-flight", buf)
				t.Logf("snapshot retention_heap_delta=%d held_frames=%d selected_record_B=%d heap_before=%d", int64(h)-int64(pre), len(buf), total, pre)
			}
			defer func() { ma68OnCompact = nil }()
			start := time.Now()
			status, e := s.agCompact(false)
			ma68OK(t, e)
			t.Logf("compact_ns=%d reclaimed=%d copied=%d groups=%d", time.Since(start).Nanoseconds(), status.BytesReclaimed, status.BytesCopied, status.Compacted)
			if !seen || status.Compacted == 0 {
				t.Fatal("fixture did not compact")
			}
			h := ma68Verify(t, s, fr)
			z, e := OpenStoreShared(s.root)
			ma68OK(t, e)
			defer z.Close()
			if ma68Verify(t, z, fr) != h {
				t.Fatal("reopen changed record digest")
			}
			t.Logf("record_fingerprint=%x", h)
		})
	}
}
func TestMA68HotHistory(t *testing.T) {
	s := ma68Store(t, 48<<10)
	const hot = 4
	for phase := uint64(0); phase < 5; phase++ {
		b := make([][]byte, 0, 600)
		for i := range 600 {
			b = append(b, ma68Record(t, i%hot, 3, uint64(i)+1+phase*600))
		}
		ma68OK(t, s.agAppend(b, nil))
	}
	x := &s.auth.ag
	x.mu.RLock()
	total, unique := 0, 0
	for _, qs := range x.older {
		total += len(qs)
		unique += len(slices.Compact(slices.Clone(qs)))
	}
	x.mu.RUnlock()
	t.Logf("historical entries=%d unique group memberships=%d", total, unique)
	if os.Getenv("MA68_EXPECT_HISTORY") == "1" && total != unique {
		t.Fatal("duplicate historical group memberships")
	}
	got, e := s.agCompact(false)
	ma68OK(t, e)
	if got.Compacted == 0 {
		t.Fatalf("no victim: %+v", got)
	}
	for i := range hot {
		fr := ma68Record(t, i, 3, 3000-uint64(hot-i)+1)
		_, p, _, check := agParse(fr)
		c, known, e := s.agLoadRecord(ma68SHA(i))
		ma68OK(t, e)
		if !known || !check || !bytes.Equal(c, p) {
			t.Fatal("last version not retained")
		}
	}
}
func BenchmarkMA68SealRead(b *testing.B) {
	for _, cnt := range []int{8, 128, 4096, 16384} {
		f, e := os.Create(filepath.Join(b.TempDir(), "sample.zrg"))
		ma68OK(b, e)
		defer f.Close()
		stream := agHeader(1)
		pos := int64(len(stream))
		var ents []agEnt
		for i := 0; i < cnt; i++ {
			fr := ma68Record(b, i, 1, 1)
			ents = append(ents, agEnt{ma68SHA(i), agLoc{1, pos, int64(len(fr)), agRecordFrame}})
			pos += int64(len(fr))
			stream = append(stream, fr...)
		}
		sf := agFrame(agSealFrame, agSealPayload(ents))
		stream = append(stream, sf...)
		buf := make([]byte, 8, 12)
		for i := range buf {
			buf[i] = byte(uint64(pos) >> (8 * i))
		}
		buf = append(buf, agTrailMagic...)
		stream = append(stream, buf...)
		_, e = f.Write(stream)
		ma68OK(b, e)
		b.Run(fmt.Sprint(cnt), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				got, off, ok := agReadSeal(f, 1, int64(len(stream)))
				if !ok || off != int64(len(stream)) || !slices.Equal(got, ents) {
					b.Fatal("sealed index differs")
				}
			}
		})
		b.Run(fmt.Sprintf("payload/%d", cnt), func(b *testing.B) {
			original := agSealPayload(ents)
			b.ReportAllocs()
			for b.Loop() {
				if !bytes.Equal(agSealPayload(ents), original) {
					b.Fatal("seal encoding drift")
				}
			}
		})
	}
}
func BenchmarkMA68Append(b *testing.B) {
	for _, count := range []int{1, 8, 64, 256} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			s := ma68Store(b, 128<<10)
			frames := ma68Frames(b, count, 4, 1)
			b.ReportAllocs()
			for b.Loop() {
				ma68OK(b, s.agAppend(frames, nil))
			}
		})
	}
}
