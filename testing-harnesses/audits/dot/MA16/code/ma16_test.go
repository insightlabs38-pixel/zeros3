package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"math/rand/v2"
	"os"
	"reflect"
	"slices"
	"testing"
)

var ma16Batches [][]compactCandidate
var ma16Tail []compactCandidate
var ma16Rank int
var ma16ID [32]byte
var ma16Report CompactResult

func ma16Store(t testing.TB) *Store {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func ma16Data(i, n int) []byte {
	v := make([]byte, n)
	copy(v, bytes.Repeat([]byte("source text: repeated invariant\n"), 1+n/32))
	binary.LittleEndian.PutUint64(v, uint64(i))
	return v
}

func ma16Cands(n int) []compactCandidate {
	c := make([]compactCandidate, n)
	for i := range c {
		b := ma16Data(i, 16)
		c[i] = compactCandidate{sum: sha256.Sum256(b), size: int64(512 + (i*7919)%(96<<10))}
	}
	return c
}

func BenchmarkMA16Batches(b *testing.B) {
	for _, n := range []int{12, 1024, 24000, 100000} {
		c := ma16Cands(n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ma16Batches, ma16Tail = planPackBatches(c, 4<<20, 512<<10)
			}
		})
	}
}

func BenchmarkMA16Index(b *testing.B) {
	s := ma16Store(b)
	for _, n := range []int{32, 2048, 20000} {
		data := make([][]byte, n)
		keys := make([][32]byte, n)
		for i := range data {
			data[i] = ma16Data(i, 64)
			keys[i] = sha256.Sum256(data[i])
		}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				b.StopTimer()
				w, e := s.newPackBuilder(tierHot, nil, n)
				if e != nil {
					b.Fatal(e)
				}
				for i, v := range data {
					w.Add(keys[i], v)
				}
				b.StartTimer()
				path, es, e := w.Finish()
				b.StopTimer()
				if e != nil || len(es) != n {
					b.Fatal(e, len(es))
				}
				ma16ID = w.sum
				if e := os.Remove(path); e != nil {
					b.Fatal(e)
				}
				b.StartTimer()
			}
		})
	}
}

func ma16OrderFixture(n int, tail bool) ([]compactCandidate, []chunkRef) {
	c := ma16Cands(n)
	p := rand.New(rand.NewPCG(12, 9092))
	p.Shuffle(n, func(i, j int) { c[i], c[j] = c[j], c[i] })
	v := make([]chunkRef, 0, n)
	for _, i := range p.Perm(n) {
		if tail && i%3 == 0 {
			continue
		}
		v = append(v, chunkRef{SHA256: fmt.Sprintf("%x", c[i].sum), Length: c[i].size})
	}
	return c, v
}

func BenchmarkMA16Rank(b *testing.B) {
	for _, tc := range []struct {
		n    int
		tail bool
	}{{64, false}, {8192, false}, {40000, false}, {40000, true}} {
		c, refs := ma16OrderFixture(tc.n, tc.tail)
		walk := func(obs rootObserver) error { obs(scopeCurrent, "audit", "object", refs); return nil }
		b.Run(fmt.Sprintf("%d/tail-%t", tc.n, tc.tail), func(b *testing.B) {
			b.ReportAllocs()
			w := make([]compactCandidate, len(c))
			for b.Loop() {
				copy(w, c)
				var e error
				ma16Rank, e = localityOrder(w, walk)
				if e != nil {
					b.Fatal(e)
				}
			}
			if ma16Rank != len(refs) {
				b.Fatal("missed rank", ma16Rank, len(refs))
			}
		})
	}
}

func ma16WindowsFixture(n, length int, mixed bool) ([]compactCandidate, map[[32]byte][]byte) {
	p := rand.New(rand.NewPCG(77, 9033))
	c := make([]compactCandidate, n)
	d := make(map[[32]byte][]byte, n)
	for i := range c {
		body := ma16Data(i, length)
		if mixed && i%3 == 2 {
			for j := range body {
				body[j] = byte(p.Uint32())
			}
		}
		key := sha256.Sum256(body)
		c[i] = compactCandidate{sum: key, size: int64(len(body))}
		d[key] = body
	}
	return c, d
}

func BenchmarkMA16Windows(b *testing.B) {
	s := ma16Store(b)
	for _, tc := range []struct {
		name          string
		n, bytes      int
		encode, mixed bool
	}{
		{"512-raw", 512, 128, false, false}, {"4096-raw", 4096, 128, false, false},
		{"512-mixed-flate", 512, 8192, true, true}, {"256-text-flate", 256, 16384, true, false},
	} {
		c, data := ma16WindowsFixture(tc.n, tc.bytes, tc.mixed)
		read := func(k [32]byte) ([]byte, error) { return bytes.Clone(data[k]), nil }
		skip := func(_ compactCandidate, e error) error { return e }
		b.Run(tc.name, func(b *testing.B) {
			comp := newBlockCompressor(tc.encode, 0)
			b.ReportAllocs()
			for b.Loop() {
				path, es, e := s.stagePack(tierHot, c, read, skip, comp)
				if e != nil || len(es) != tc.n {
					b.Fatal(e, len(es))
				}
				if e = os.Remove(path); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func ma16Native(t testing.TB, n int) (*Store, *liveSet) {
	t.Helper()
	s := ma16Store(t)
	if e := s.CreateBucket("audit"); e != nil {
		t.Fatal(e)
	}
	for i := range n {
		body := ma16Data(i, 144)
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
		if e != nil {
			t.Fatal(e)
		}
		if _, e = s.commitIngested("audit", fmt.Sprintf("object-%07d", i), ing, "text/plain", nil, putCondition{}); e != nil {
			t.Fatal(e)
		}
	}
	rr, e := s.reachabilityScan(false, nil)
	if e != nil || !rr.OK() {
		t.Fatal(e, rr.Issues)
	}
	return s, rr.liveSet()
}

func BenchmarkMA16Compact(b *testing.B) {
	for _, n := range []int{64, 768} {
		s, live := ma16Native(b, n)
		opt := compactOptions{Layout: layoutLocality, DryRun: true, TargetBytes: 8192, MinBytes: 1024}
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var e error
				ma16Report, e = s.compactLive(live, opt)
				if e != nil {
					b.Fatal(e)
				}
			}
			if ma16Report.LocalityRanked != n {
				b.Fatal("not native locality lane", ma16Report)
			}
		})
	}
}

func TestMA16Batches(t *testing.T) {
	for n := range 164 {
		c := ma16Cands(n)
		for _, target := range []int64{16, 1024, 1 << 16, 1 << 20, 1 << 22} {
			var parsed [][]compactCandidate
			var tail []compactCandidate
			var size int64
			for _, row := range c {
				tail = append(tail, row)
				size += row.size + packRecordHeaderSize
				if size >= target {
					parsed = append(parsed, tail)
					tail, size = nil, 0
				}
			}
			if len(tail) > 0 {
				if size >= target/8 {
					parsed, tail = append(parsed, tail), nil
				} else if len(parsed) > 0 {
					parsed[len(parsed)-1] = append(parsed[len(parsed)-1], tail...)
					tail = nil
				}
			}
			got, extra := planPackBatches(c, target, target/8)
			if !reflect.DeepEqual(got, parsed) || !reflect.DeepEqual(extra, tail) {
				t.Fatal("batch/tail differs", n, target)
			}
			if len(got) > 0 {
				row := c[0]
				got[0][0] = compactCandidate{}
				if c[0] != row {
					t.Fatal("batch aliases original")
				}
			}
		}
	}
}
func TestMA16Rank(t *testing.T) {
	for _, n := range []int{64, 255, 256, 8192} {
		for _, tail := range []bool{false, true} {
			c, refs := ma16OrderFixture(n, tail)
			walk := func(obs rootObserver) error {
				obs(scopeCurrent, "audit", "object", refs)
				obs(scopeHistory, "audit", "object", refs)
				return nil
			}
			want := slices.Clone(c)
			first := make(map[[32]byte]uint32)
			for i, r := range refs {
				d, _ := decodeHexSHA256(r.SHA256)
				first[d] = uint32(i + 1)
			}
			for i := range want {
				want[i].rank = first[want[i].sum]
			}
			slices.SortFunc(want, func(a, b compactCandidate) int {
				if a.rank == 0 && b.rank == 0 {
					return bytes.Compare(a.sum[:], b.sum[:])
				}
				if a.rank == 0 {
					return 1
				}
				if b.rank == 0 {
					return -1
				}
				return int(a.rank) - int(b.rank)
			})
			got, e := localityOrder(c, walk)
			if e != nil || got != len(refs) || !slices.Equal(c, want) {
				t.Fatal("rank/order changed", n, tail, got, e)
			}
		}
	}
}

func TestMA16Index(t *testing.T) {
	s := ma16Store(t)
	for _, n := range []int{0, 1, 255, 256, 257, 4096} {
		w, e := s.newPackBuilder(tierHot, nil, n)
		if e != nil {
			t.Fatal(e)
		}
		var hdr [packHeaderSize]byte
		putPackHeader(hdr[:])
		expected := append([]byte(nil), hdr[:]...)
		var entries []packEntry
		for i := range n {
			data := ma16Data(i, 72)
			k := sha256.Sum256(data)
			w.Add(k, data)
			e := packEntry{sha: k, off: uint64(len(expected) + packRecordHeaderSize), stored: uint32(len(data)), logical: uint32(len(data)), codec: packCodecRaw}
			var h [packRecordHeaderSize]byte
			putPackRecordHeader(h[:], e)
			expected = append(expected, h[:]...)
			expected = append(expected, data...)
			entries = append(entries, e)
		}
		end := uint64(len(expected))
		index := make([]byte, n*packIndexEntrySize)
		for i, e := range entries {
			putPackIndexEntry(index[i*packIndexEntrySize:], e)
		}
		expected = append(expected, index...)
		sum := sha256.Sum256(expected)
		var footer [packFooterSize]byte
		putPackFooter(footer[:], uint64(n), end, sum, crc32.Checksum(index, packCRC))
		expected = append(expected, footer[:]...)
		path, actual, e := w.Finish()
		if e != nil || !slices.Equal(actual, entries) || w.sum != sum {
			t.Fatal(n, "finish bytes", e)
		}
		raw, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(raw, expected) {
			t.Fatal(n, "pack differs", e)
		}
		if n > 0 {
			if _, _, e := verifyPackFile(path); e != nil {
				t.Fatal(n, "verify reopened pack", e)
			}
		}
	}
}

func TestMA16Parallel(t *testing.T) {
	s := ma16Store(t)
	for _, zipped := range []bool{false, true} {
		batch, data := ma16WindowsFixture(257, 4096, true)
		read := func(d [32]byte) ([]byte, error) { return bytes.Clone(data[d]), nil }
		skip := func(_ compactCandidate, e error) error { return e }
		t.Setenv("ZEROS3_MAINT_WORKERS", "1")
		pref, eref, e := s.stagePack(tierHot, batch, read, skip, newBlockCompressor(zipped, 0))
		if e != nil {
			t.Fatal(e)
		}
		want, e := os.ReadFile(pref)
		if e != nil {
			t.Fatal(e)
		}
		t.Setenv("ZEROS3_MAINT_WORKERS", "4")
		pp, ep, e := s.stagePack(tierHot, batch, read, skip, newBlockCompressor(zipped, 0))
		if e != nil {
			t.Fatal(e)
		}
		got, e := os.ReadFile(pp)
		if e != nil || !bytes.Equal(want, got) || !slices.Equal(eref, ep) {
			t.Fatal("worker order or bytes changed", zipped, e)
		}
		h := sha256.Sum256(got)
		t.Logf("physical pack zipped=%t SHA=%x bytes=%d", zipped, h, len(got))
		_, _, e = verifyPackFile(pp)
		if e != nil {
			t.Fatal(e)
		}
	}
}
