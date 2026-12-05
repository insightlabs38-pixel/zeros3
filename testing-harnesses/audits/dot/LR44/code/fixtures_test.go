package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

type m71Store struct {
	p              map[[32]byte][]byte
	calls, logical int64
}

func (s *m71Store) add(b []byte) [32]byte {
	id := sha256.Sum256(b)
	s.p[id] = b
	return id
}
func (s *m71Store) Size(id [32]byte) (int64, error) {
	if b, ok := s.p[id]; ok {
		return int64(len(b)), nil
	}
	return 0, errRepMissing
}
func (s *m71Store) ReadAt(id [32]byte, b []byte, off int64) (int, error) {
	x, ok := s.p[id]
	if !ok {
		return 0, errRepMissing
	}
	s.calls++
	if off < 0 || off > int64(len(x)) {
		return 0, io.EOF
	}
	n := copy(b, x[off:])
	s.logical += int64(n)
	if n != len(b) {
		return n, io.EOF
	}
	return n, nil
}
func m71OK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func m71Corpus(name string) ([]byte, error) {
	r := rand.New(rand.NewPCG(71, 67))
	if name == "gofmt" {
		x, e := os.ReadFile(filepath.Join(os.Getenv("MA71_FIXTURES"), "gofmt-holdout.bin"))
		if e != nil {
			return nil, e
		}
		return x[:min(1024<<10, len(x))], nil
	}
	b := make([]byte, 0, 1<<20)
	if name == "random" {
		b = b[:cap(b)]
		for i := range b {
			b[i] = byte(r.Uint64())
		}
		return b, nil
	}
	pattern := [8]string{"alpha", "bravo", "charlie", "delta", "echo", "foxtrot", "golf", "hotel"}
	for len(b) < 1<<20 {
		b = fmt.Appendf(b, "user=%s-%06d node=%04d code=%x task=%s stage=%02d\n", pattern[r.IntN(len(pattern))], r.IntN(1<<17), r.IntN(4096), r.Uint32(), pattern[r.IntN(len(pattern))], r.IntN(32))
	}
	return b, nil
}

func m71Gzip(t testing.TB, b []byte, stride int) []byte {
	t.Helper()
	var out bytes.Buffer
	w, e := gzip.NewWriterLevel(&out, 6)
	m71OK(t, e)
	w.Name = "df39-translation"
	for i := 0; i < len(b); i += stride {
		_, e = w.Write(b[i:min(i+stride, len(b))])
		m71OK(t, e)
		if i+stride < len(b) {
			m71OK(t, w.Flush())
		}
	}
	m71OK(t, w.Close())
	return out.Bytes()
}

func m71Members(s *m71Store, b []byte, stride int) []repMember {
	var out []repMember
	for i := 0; i < len(b); i += stride {
		p := b[i:min(i+stride, len(b))]
		out = append(out, repMember{Role: repStored, SHA: s.add(p), Size: int64(len(p))})
	}
	return out
}

type m71Case struct {
	store  *m71Store
	call   *repCall
	target []byte
	plan   *deflateTranslatePlan
	nonRaw int
}

func m71Fixture(t testing.TB, name, mode string, stride int) m71Case {
	t.Helper()
	x, e := m71Corpus(name)
	m71OK(t, e)
	b := m71Gzip(t, x, stride)
	base := b
	if mode == "relative" || mode == "distance-corrected" {
		x = bytes.Clone(x)
		for i := 7103; i < len(x); i += 33013 {
			x[i] ^= 7
		}
		b = m71Gzip(t, x, stride)
	}
	s := &m71Store{p: make(map[[32]byte][]byte)}
	parts := m71Members(s, base, 32768)
	wire, closure, st, e := compileDeflateTranslation(context.Background(), base, b, mode, parts, s.add)
	m71OK(t, e)
	rep := &repObject{Kind: repKindDeflateTranslate, Size: int64(len(b)), Members: closure, Recipe: wire}
	p, e := parseDeflateTranslate(wire)
	m71OK(t, e)
	return m71Bind(t, s, rep, p, b, st.PlannedBlocks)
}

func m71Bind(t testing.TB, s *m71Store, rep *repObject, p *deflateTranslatePlan, target []byte, nonRaw int) m71Case {
	t.Helper()
	r, e := rep.marshal()
	m71OK(t, e)
	id := s.add(r)
	env := &repEnv{Src: s, Limits: repProdLimits, Cache: newRepReadCache(64 << 20)}
	call, e := env.open(id)
	m71OK(t, e)
	if total, sum, e := env.reconstruct(id, io.Discard); e != nil || total != int64(len(target)) || sum != sha256.Sum256(target) {
		t.Fatalf("full native translation %d %x %v", total, sum, e)
	}
	return m71Case{s, call, target, p, nonRaw}
}

// Valid raw DEFLATE segmentation into many deliberately unaligned independent
// records. Only the already-authenticated bit positions vary; no bogus packet.
func m71Synthetic(t testing.TB, frames int) m71Case {
	t.Helper()
	x, e := m71Corpus("log")
	m71OK(t, e)
	b := m71Gzip(t, x, len(x))
	h, stream, e := splitTranslationGzip(b)
	m71OK(t, e)
	body := b[h : len(b)-8]
	end := len(body)*8 - int(stream.TailPadLen)
	s := &m71Store{p: make(map[[32]byte][]byte)}
	part := m71Members(s, b, 4096)
	m := translateIndex{BaseSize: len(b), Size: len(b), HeaderLen: h, DeflateLen: len(body),
		Header: b[:h], Trailer: b[len(b)-8:], Tail: stream.TailPadBits, Pad: stream.TailPadLen, Root: sha256.Sum256(b)}
	for _, v := range part {
		m.Sources = append(m.Sources, v.SHA)
		m.SourceSizes = append(m.SourceSizes, int(v.Size))
	}
	for i := 0; i < frames; i++ {
		a, z := i*end/frames, (i+1)*end/frames
		data := translateRawBlock(body, a, z)
		k := s.add(data)
		part = append(part, repMember{Role: repStored, SHA: k, Size: int64(len(data))})
		m.Frames = append(m.Frames, translateFrame{Start: a, End: z, Raw: true, Program: k, Sum: k})
	}
	j, e := json.Marshal(m)
	m71OK(t, e)
	wire := binary.LittleEndian.AppendUint32(nil, uint32(h))
	wire = append(wire, byte(0))
	wire = append(wire, xdDeflate(j, packPriceLevel)...)
	p, e := parseDeflateTranslate(wire)
	m71OK(t, e)
	return m71Bind(t, s, &repObject{Kind: repKindDeflateTranslate, Size: int64(len(b)), Members: part, Recipe: wire}, p, b, 0)
}

func (x m71Case) read(t testing.TB, a, n int, w *bytes.Buffer) {
	t.Helper()
	w.Reset()
	x.call.work = nil
	m71OK(t, deflateTranslateRead(x.call, int64(a), int64(n), w))
	if !bytes.Equal(w.Bytes(), x.target[a:a+n]) {
		t.Fatalf("wrong output %d+%d", a, n)
	}
}

func TestMA71Native(t *testing.T) {
	for _, caseName := range []string{"many", "direct", "exact", "relative", "distance-corrected", "gofmt"} {
		t.Run(caseName, func(t *testing.T) {
			var x m71Case
			if caseName == "many" {
				x = m71Synthetic(t, 2048)
			} else if caseName == "gofmt" {
				x = m71Fixture(t, "gofmt", "exact", 16384)
			} else {
				x = m71Fixture(t, "log", caseName, 16384)
			}
			t.Logf("artifacts recipe=%x output=%x frames=%d translated=%d members=%d", sha256.Sum256(x.call.Rep.Recipe), sha256.Sum256(x.target), len(x.plan.index.Frames), x.nonRaw, len(x.call.Rep.Members))
			pts := []int{0, 1, x.plan.index.HeaderLen - 1, x.plan.index.HeaderLen, len(x.target) - 9, len(x.target) - 8, len(x.target)}
			for _, f := range x.plan.index.Frames {
				if len(pts) > 160 {
					break
				}
				k := x.plan.index.HeaderLen + f.Start/8
				pts = append(pts, k-1, k, k+1)
			}
			var buf bytes.Buffer
			for _, a := range pts {
				for _, n := range []int{0, 1, 7, 128, 4096} {
					if a >= 0 && a+n <= len(x.target) {
						x.read(t, a, n, &buf)
					}
				}
			}
			x.read(t, 0, len(x.target), &buf)
		})
	}
}

func BenchmarkMA71Native(b *testing.B) {
	for _, name := range []string{"many", "exact", "relative", "gofmt"} {
		b.Run(name, func(b *testing.B) {
			var x m71Case
			if name == "many" {
				x = m71Synthetic(b, 3072)
			} else if name == "gofmt" {
				x = m71Fixture(b, "gofmt", "exact", 16384)
			} else {
				x = m71Fixture(b, "log", name, 16384)
			}
			for _, shape := range []string{"128", "4096", "whole"} {
				b.Run(shape, func(b *testing.B) {
					var a, n int
					switch shape {
					case "128":
						n = 128
					case "4096":
						n = 4096
					default:
						n = len(x.target)
					}
					if n < len(x.target) {
						a = len(x.target)/2 - 7
					}
					var buf bytes.Buffer
					buf.Grow(n)
					x.read(b, a, n, &buf)
					x.store.calls, x.store.logical = 0, 0
					b.SetBytes(int64(n))
					b.ReportAllocs()
					for b.Loop() {
						x.read(b, a, n, &buf)
					}
					b.ReportMetric(float64(x.store.calls)/float64(b.N), "srcCalls/op")
					b.ReportMetric(float64(x.store.logical)/float64(b.N), "bodyB/op")
					b.ReportMetric(float64(x.nonRaw), "planFrames")
				})
			}
		})
	}
}

func BenchmarkMA71Compiler(b *testing.B) {
	for _, name := range []string{"log", "gofmt"} {
		for _, mode := range []string{"exact", "relative", "distance-corrected"} {
			b.Run(name+"/"+mode, func(b *testing.B) {
				x, e := m71Corpus(name)
				m71OK(b, e)
				base := m71Gzip(b, x, 16384)
				for i := 7103; i < len(x); i += 33013 {
					x[i] ^= 7
				}
				target := m71Gzip(b, x, 16384)
				store := &m71Store{p: make(map[[32]byte][]byte)}
				parts := m71Members(store, base, 32768)
				var wireSize int
				b.ReportAllocs()
				for b.Loop() {
					wire, _, st, e := compileDeflateTranslation(context.Background(), base, target, mode, parts, sha256.Sum256)
					m71OK(b, e)
					if len(wire) == 0 || st.PlannedBlocks < 1 {
						b.Fatal("compiler did not produce translation")
					}
					wireSize = len(wire)
				}
				b.ReportMetric(float64(wireSize), "wireB")
			})
		}
	}
}

func TestMA71CellKey(t *testing.T) {
	r := rand.New(rand.NewPCG(932, 17))
	for _, n := range []int{0, 1, 8, 16, 31, 64, 128, 1024, 4096} {
		x := make([]repDFToken, n)
		h := sha256.New()
		_, _ = h.Write([]byte{1})
		total := 1
		var tmp [binary.MaxVarintLen64]byte
		for i := range x {
			x[i] = repDFToken(r.Uint32())
			p := binary.PutUvarint(tmp[:], uint64(x[i]))
			total += p
			_, _ = h.Write(tmp[:p])
		}
		if total <= 0 {
			t.Fatal("invalid test")
		}
		sizeN := binary.PutUvarint(tmp[:], uint64(n))
		if n == 0 {
			sizeN = 0
		} // The original directory gives zero count bytes here.
		sha, size := detachedDeflateCellKey(x)
		if !bytes.Equal(sha[:], h.Sum(nil)) || size != total+sizeN {
			t.Fatalf("cell width %d differs", n)
		}
	}
}

func BenchmarkMA71CellKey(b *testing.B) {
	for _, n := range []int{32, 128, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			r := rand.New(rand.NewPCG(932, 17))
			x := make([]repDFToken, n)
			for i := range x {
				x[i] = repDFToken(r.Uint32())
			}
			b.ReportAllocs()
			for b.Loop() {
				sha, size := detachedDeflateCellKey(x)
				if sha[6] == 0 && size == 0 {
					b.Fatal("key shape")
				}
			}
		})
	}
}

func TestMA71BindingBudget(t *testing.T) {
	x := m71Synthetic(t, 1024)
	price := int64(1024*len(x.plan.index.Frames) + 512*len(x.plan.index.SourceTables) + len(x.call.Rep.Recipe))
	x.call.env.Cache = newRepReadCache(4 * price)
	var b bytes.Buffer
	x.read(t, 8192, 128, &b)
	if v := x.call.env.Cache.getDerived(x.call.ID); v == nil {
		t.Fatal("larger binding prevented cache reuse at old parsed-plan budget")
	}
	x.read(t, 8192, 128, &b)
}
