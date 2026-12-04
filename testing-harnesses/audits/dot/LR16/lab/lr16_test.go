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
	"sync"
	"sync/atomic"
	"testing"
)

func lr16Prefix(t testing.TB, size int64) *os.File {
	t.Helper()
	f, e := os.Create(filepath.Join(t.TempDir(), "prefix"))
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { f.Close() })
	b := make([]byte, 1<<20)
	x := uint64(9)
	for i := range b {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		b[i] = byte(x)
	}
	for j := int64(0); j < size; j += int64(len(b)) {
		b[0] = byte(j >> 20)
		if _, e = f.Write(b[:min(int64(len(b)), size-j)]); e != nil {
			t.Fatal(e)
		}
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	return f
}

// Each alternative recomputes every required block; prefix reuse is identical
// to stock only for an already adopted generation during publication.
func lr16Hash(f *os.File, to int64, prior [][32]byte, priorTo int64, chunk int, static bool, laneLimit int) ([][32]byte, error) {
	if chunk == 0 {
		return journalBlockHashes(f, to, prior, priorTo)
	}
	block := nsHashBlock
	if to < 0 || to > 0 && to < journalHeaderSize+4 {
		return nil, fmt.Errorf("invalid offset")
	}
	out := make([][32]byte, (to+block-1)/block)
	reuse := min(int(priorTo/block), len(prior), len(out))
	copy(out, prior[:reuse])
	if reuse == len(out) {
		return out, nil
	}
	lanes := min(runtime.GOMAXPROCS(0), laneLimit, len(out)-reuse)
	var cursor atomic.Int64
	cursor.Store(int64(reuse))
	var wg sync.WaitGroup
	var errs [8]error
	work := func(w int) {
		buf := make([]byte, min(int64(chunk), to-int64(reuse)*block))
		for j := reuse + w; ; j += lanes {
			i := j
			if !static {
				i = int(cursor.Add(1) - 1)
			}
			if i >= len(out) {
				return
			}
			off := int64(i) * block
			size := min(block, to-off)
			h := sha256.New()
			n, e := io.CopyBuffer(h, io.NewSectionReader(f, off, size), buf)
			if e != nil || n != size {
				if e == nil {
					e = io.ErrUnexpectedEOF
				}
				errs[w] = e
				return
			}
			h.Sum(out[i][:0])
		}
	}
	if lanes == 1 {
		work(0)
	} else {
		for w := range lanes {
			if w == 0 {
				continue
			}
			wg.Go(func() { work(w) })
		}
		work(0)
		wg.Wait()
	}
	for _, e := range errs {
		if e != nil {
			return nil, e
		}
	}
	return out, nil
}

var lr16arms = []struct {
	name   string
	chunk  int
	static bool
	lanes  int
}{
	{"stock", 0, false, 8}, {"dynamic1m", 1 << 20, false, 8}, {"dynamic256k", 256 << 10, false, 8}, {"dynamic64k", 64 << 10, false, 8},
	{"static256k", 256 << 10, true, 8}, {"bounded256k", 256 << 10, false, 2},
}

func TestLR16PrefixExact(t *testing.T) {
	f := lr16Prefix(t, 33<<20)
	for _, n := range []int64{0, 29, 4097, 16 << 20, (16 << 20) + 29, 33 << 20} {
		for _, covered := range []int64{0, min(17<<20, n), n} {
			prior, e := journalBlockHashes(f, covered, nil, 0)
			if e != nil {
				t.Fatal(e)
			}
			want, e := journalBlockHashes(f, n, prior, covered)
			if e != nil {
				t.Fatal(e)
			}
			for _, a := range lr16arms {
				got, e := lr16Hash(f, n, prior, covered, a.chunk, a.static, a.lanes)
				if e != nil || !slices.Equal(want, got) {
					t.Fatalf("%d/%d/%s: %v", n, covered, a.name, e)
				}
			}
		}
	}
}
func BenchmarkLR16Prefix(b *testing.B) {
	for _, n := range []int64{8 << 10, 1 << 20, 17 << 20, 96 << 20} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			f := lr16Prefix(b, n)
			for _, cov := range []int64{0, max(0, n-(4<<20))} {
				prior, e := journalBlockHashes(f, cov, nil, 0)
				if e != nil {
					b.Fatal(e)
				}
				for _, a := range lr16arms {
					b.Run(fmt.Sprintf("covered-%d/%s", cov, a.name), func(b *testing.B) {
						b.ReportAllocs()
						b.SetBytes(n - (cov/nsHashBlock)*nsHashBlock)
						for b.Loop() {
							if _, e := lr16Hash(f, n, prior, cov, a.chunk, a.static, a.lanes); e != nil {
								b.Fatal(e)
							}
						}
					})
				}
				if n <= 4<<20 {
					break
				}
			}
		})
	}
}

func lr16Put(s *Store, bucket, key string, body []byte) (*objectEntry, error) {
	defer s.beginOp()()
	if e := s.HeadBucket(bucket); e != nil {
		return nil, e
	}
	ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
	if e != nil {
		return nil, e
	}
	return s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
}

func lr16Seed(t testing.TB, grouped bool, rows, covered int, overwrite bool) string {
	t.Helper()
	if grouped {
		t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	} else {
		t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
	}
	dir := t.TempDir()
	s, e := openStoreWith(dir, true, true, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("lab"); e != nil {
		t.Fatal(e)
	}
	payload := []byte("fixed repeated body with key-specific version history")
	for i := range rows {
		k := i
		if overwrite {
			k = i % 128
		}
		key := fmt.Sprintf("prefix/team-%03d/build-%06d/artifact.bin", k%31, k)
		if _, e = lr16Put(s, "lab", key, payload); e != nil {
			t.Fatal(e)
		}
		if i+1 == covered {
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	return dir
}
func lr16Open(t testing.TB, root string, use bool) *Store {
	t.Helper()
	s, e := openStoreWith(root, false, use, false)
	if e != nil {
		t.Fatal(e)
	}
	return s
}
func TestLR16NativeExact(t *testing.T) {
	for _, g := range []bool{false, true} {
		for _, overwrite := range []bool{false, true} {
			for _, covered := range []int{1, 125, 250} {
				t.Run(fmt.Sprintf("%t/%t/%d", g, overwrite, covered), func(t *testing.T) {
					root := lr16Seed(t, g, 250, covered, overwrite)
					a := lr16Open(t, root, false)
					defer a.Close()
					b := lr16Open(t, root, true)
					defer b.Close()
					if b.ns.gen == nil || a.journal.nextSeq != b.journal.nextSeq || a.journal.writeOffset != b.journal.writeOffset {
						t.Fatal("journal or V4 adoption differs")
					}
					for i := range 250 {
						k := i
						if overwrite {
							k = i % 128
						}
						key := fmt.Sprintf("prefix/team-%03d/build-%06d/artifact.bin", k%31, k)
						x, e := a.objFind("lab", key)
						if e != nil {
							t.Fatal(e)
						}
						y, e := b.objFind("lab", key)
						if e != nil {
							t.Fatal(e)
						}
						if x == nil || y == nil || x.seq != y.seq || x.manifestSHA256 != y.manifestSHA256 || x.size != y.size {
							t.Fatalf("object %s differs", key)
						}
						hx, e := a.histFind("lab", key)
						if e != nil {
							t.Fatal(e)
						}
						hy, e := b.histFind("lab", key)
						if e != nil {
							t.Fatal(e)
						}
						if len(hx) != len(hy) {
							t.Fatalf("history length for %s differs", key)
						}
						for j := range hx {
							if hx[j].versionID != hy[j].versionID || hx[j].manifestSHA256 != hy[j].manifestSHA256 {
								t.Fatal("history differs")
							}
						}
					}
				})
			}
		}
	}
}
func BenchmarkLR16Open(b *testing.B) {
	for _, g := range []bool{false, true} {
		for _, overwrite := range []bool{false, true} {
			for _, covered := range []int{512, 1792, 2048} {
				b.Run(fmt.Sprintf("group-%t/churn-%t/covered-%d", g, overwrite, covered), func(b *testing.B) {
					root := lr16Seed(b, g, 2048, covered, overwrite)
					j, _ := os.Stat(filepath.Join(root, "journal", "visibility.log"))
					cp, _ := os.Stat(filepath.Join(root, "journal", nsGenName))
					for _, use := range []bool{false, true} {
						b.Run(fmt.Sprintf("v4-%t", use), func(b *testing.B) {
							b.ReportAllocs()
							for b.Loop() {
								s := lr16Open(b, root, use)
								if e := s.Close(); e != nil {
									b.Fatal(e)
								}
							}
							if j != nil && cp != nil {
								b.ReportMetric(float64(j.Size()), "journal-B")
								b.ReportMetric(float64(cp.Size()), "v4-B")
							}
						})
					}
				})
			}
		}
	}
}

func BenchmarkLR16Publish(b *testing.B) {
	for _, group := range []bool{false, true} {
		for _, churn := range []bool{false, true} {
			for _, cover := range []int{0, 512, 1792} {
				b.Run(fmt.Sprintf("group-%t/churn-%t/prior-%d", group, churn, cover), func(b *testing.B) {
					b.ReportAllocs()
					for i := 0; i < b.N; i++ {
						b.StopTimer()
						dir := lr16Seed(b, group, 2048, cover, churn)
						s, e := openStoreWith(dir, true, true, false)
						if e != nil {
							b.Fatal(e)
						}
						b.StartTimer()
						e = s.nsConsolidate(true)
						b.StopTimer()
						if e != nil {
							b.Fatal(e)
						}
						st, e := os.Stat(filepath.Join(dir, "journal", nsGenName))
						if e != nil {
							b.Fatal(e)
						}
						b.ReportMetric(float64(st.Size()), "v4-B")
						if e = s.Close(); e != nil {
							b.Fatal(e)
						}
						if e = os.RemoveAll(dir); e != nil {
							b.Fatal(e)
						}
					}
				})
			}
		}
	}
}
