package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func ma53Release(tb testing.TB, name string) []byte {
	tb.Helper()
	dir := os.Getenv("MA53_FIXTURES")
	if dir == "" {
		tb.Fatal("MA53_FIXTURES is required")
	}
	b, e := os.ReadFile(filepath.Join(dir, name))
	if e != nil {
		tb.Fatal(e)
	}
	return b
}

func ma53PublishPin(tb testing.TB, s *Store, b []byte) *authRecord {
	tb.Helper()
	ps, e := s.authWritePieces(context.Background(), b)
	if e != nil {
		tb.Fatal(e)
	}
	rec := &authRecord{SHA: sha256.Sum256(b), Size: int64(len(b)), Gen: 1, Form: authFormPin, Pieces: ps}
	if e = s.authPublish(rec); e != nil {
		tb.Fatal(e)
	}
	return rec
}

func ma53Inventory(tb testing.TB, grouped bool, count int) (*authLab, manifestV1, []byte) {
	tb.Helper()
	old := agWanted
	agWanted = grouped
	tb.Cleanup(func() { agWanted = old })
	l := newAuthLab(tb)
	data := ma53Release(tb, "lua.tar")
	// The large pin's physical pieces intentionally differ from original CDC.
	l.put("target", data)
	ma53PublishPin(tb, l.s, data)
	if l.s.agOn() != grouped {
		tb.Fatal("wrong record layout")
	}
	for j := 0; j < count; j++ {
		p := []byte(fmt.Sprintf("MA53 verified independent body %08d", j))
		ma53PublishPin(tb, l.s, p)
	}
	return l, l.man("target"), data
}

func ma53CostOracle(s *Store, man manifestV1, off, n int64) (int64, bool, error) {
	sha, derr := decodeHexSHA256(man.ObjectSHA256)
	if derr != nil {
		return 0, false, derr
	}
	if rec, lerr := s.authLoad(sha); lerr != nil || rec == nil {
		return 0, false, lerr
	}
	ctx := s.newAuthCtx()
	ctx.cc = nil
	defer ctx.close()
	body, _, e := ctx.body(sha, 0, 1)
	if e != nil {
		return 0, true, e
	}
	if off < 0 || off >= body.Size() || n <= 0 {
		return 0, true, errors.New("authority: read cost range is outside the body")
	}
	p := make([]byte, min(n, body.Size()-off))
	if k, e := body.ReadAt(p, off); k != len(p) {
		if e == nil {
			e = io.ErrUnexpectedEOF
		}
		return ctx.fetched, true, e
	}
	return ctx.fetched, true, nil
}

func ma53CheckCost(t *testing.T, l *authLab, man manifestV1, name string) {
	t.Helper()
	rng := rand.New(rand.NewSource(5301))
	pairs := [][2]int64{{0, 1}, {4, 4096}, {524279, 21412}, {0, 2 << 20}, {man.TotalLength - 7, 10000}, {-1, 1}, {0, 0}, {man.TotalLength, 128}}
	for range 20 {
		pairs = append(pairs, [2]int64{rng.Int63n(man.TotalLength), 1 + rng.Int63n(600000)})
	}
	hx := sha256.New()
	for _, q := range pairs {
		a, ok, e := l.s.AuthorityReadCost(man, q[0], q[1])
		b, w, f := ma53CostOracle(l.s, man, q[0], q[1])
		if a != b || ok != w || fmt.Sprint(e) != fmt.Sprint(f) {
			t.Fatalf("scope=%s range=%v got %d %t %v want %d %t %v", name, q, a, ok, e, b, w, f)
		}
		fmt.Fprintf(hx, "%v %d %t %v\n", q, a, ok, e)
	}
	t.Logf("MA53COST mode=%s cases=%d receipt=%x", name, len(pairs), hx.Sum(nil))
}

func TestMA53NativeCost(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			l, m, data := ma53Inventory(t, grouped, 4)
			ma53CheckCost(t, l, m, fmt.Sprintf("grouped=%t/pin", grouped))
			// An ordinary CDC object has no authority read cost.
			l.put("untouched", []byte("separate CDC object"))
			ma53CheckCost(t, l, l.man("untouched"), fmt.Sprintf("grouped=%t/cdc", grouped))
			// Repeated pin pieces must not imply repeated logical fetches.
			v := bytes.Repeat(data[:1], (2<<20)+41)
			l.put("repeat", v)
			r := ma53PublishPin(t, l.s, v)
			matched := false
			for i := 1; i < len(r.Pieces); i++ {
				matched = matched || r.Pieces[i] == r.Pieces[i-1]
			}
			if !matched {
				t.Fatalf("repeat fixture did not contain repeated stored pieces: %d", len(r.Pieces))
			}
			ma53CheckCost(t, l, l.man("repeat"), fmt.Sprintf("grouped=%t/repeat", grouped))
		})
	}
}

func TestMA53NativeNonPinCost(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			old := agWanted
			agWanted = grouped
			t.Cleanup(func() { agWanted = old })
			l := newAuthLab(t)
			v := authHistory(181, 4, 800_000)
			for _, p := range v {
				l.put("versioned", p)
			}
			l.migrate(AuthPolicy{MinSaving: .05, AllowDelta: true})
			m := l.man("versioned")
			rec := mustLoad(t, l.s, sha256.Sum256(v[len(v)-1]))
			if rec.Form != authFormDelta {
				t.Fatalf("required native delta, found form=%d", rec.Form)
			}
			ma53CheckCost(t, l, m, fmt.Sprintf("grouped=%t/delta", grouped))
		})
	}
}

func TestMA53NativeReadCopy(t *testing.T) {
	for _, grouped := range []bool{false, true} {
		t.Run(fmt.Sprint(grouped), func(t *testing.T) {
			l, m, data := ma53Inventory(t, grouped, 53)
			got, e := l.s.authAvailable(m)
			if e != nil || !got {
				t.Fatalf("availability=%t %v", got, e)
			}
			l.reclaim()
			initial := sha256.New()
			realVirtual := 0
			off := int64(0)
			for _, c := range m.Chunks {
				sum, e := decodeHexSHA256(c.SHA256)
				if e != nil {
					t.Fatal(e)
				}
				n, e := l.s.casStatOrVirtual(sum)
				if e != nil || n != c.Length {
					t.Fatalf("chunk stat %d %v expected %d", n, e, c.Length)
				}
				loc, ok := ma53IndexFind(l.s, sum)
				if !ok || loc.ln != c.Length || loc.sha != sha256.Sum256(data) {
					t.Fatalf("wrong logical location %+v %v", loc, ok)
				}
				b, virtual, e := l.s.casReadOrVirtual(sum)
				if e != nil || !bytes.Equal(b, data[off:off+n]) {
					t.Fatalf("wrong reconstructed range %d+%d %v", off, n, e)
				}
				if virtual {
					realVirtual++
				}
				fmt.Fprintf(initial, "%s %d %d %t\n", c.SHA256, loc.off, loc.ln, virtual)
				off += c.Length
			}
			if realVirtual == 0 {
				t.Fatal("never read an actual virtual chunk")
			}
			if _, _, e = l.s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "target", DstBucket: "b", DstKey: "copy"}); e != nil {
				t.Fatal(e)
			}
			l.want["copy"] = data
			l.close()
			l.open()
			l.exact("retained grouped/loose pin and copy")
			t.Logf("MA53NATIVE grouped=%t chunks=%d virtual=%d locations=%x content=%x", grouped, len(m.Chunks), realVirtual, initial.Sum(nil), sha256.Sum256(l.read("copy", byteRange{0, int64(len(data)) - 1})))
		})
	}
}

func ma53PostEntries(n int) []authSimilarityEntry {
	q := make([]authSimilarityEntry, n)
	for i := range q {
		f := uint64(i) * 0x517cc1b727220a95
		if i%7 == 0 {
			f = 0xe05e3514346837b1
		}
		q[i] = authSimilarityEntry{feature: f, id: uint32(i + 1)}
	}
	slices.Reverse(q)
	return q
}

func TestMA53Posting(t *testing.T) {
	for _, n := range []int{0, 42, 128, 129, 1041, 5948, 5950, 65537, 245759, 245760, 260000} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			var b bytes.Buffer
			q := ma53PostEntries(n)
			if e := writeAuthSimilarityRun(&b, 59, q); e != nil {
				t.Fatal(e)
			}
			run, e := openAuthSimilarityRun(bytes.NewReader(b.Bytes()), int64(b.Len()))
			if e != nil {
				t.Fatal(e)
			}
			want := sha256.Sum256(b.Bytes())
			if want != run.digest || int(run.count) != n {
				t.Fatalf("digest or case count %x %x", want, run.digest)
			}
			x := sha256.New()
			for _, lim := range []int{0, 1, 13, 63, 64, 128, 129} {
				ids, e := run.lookupNewest(0xe05e3514346837b1, lim)
				if e != nil {
					t.Fatal(e)
				}
				var ex []uint32
				for j := 0; j < n; j += 7 {
					ex = append(ex, uint32(j+1))
				}
				ex = ex[max(0, len(ex)-min(lim, 128)):]
				if !slices.Equal(ids, ex) {
					t.Fatalf("newest postings at limit=%d changed %v %v", lim, ids, ex)
				}
				for _, id := range ids {
					var a [4]byte
					binary.LittleEndian.PutUint32(a[:], id)
					x.Write(a[:])
				}
			}
			t.Logf("MA53POST n=%d prefix=%d bytes=%d sha=%x newest=%x", n, run.prefix, b.Len(), want, x.Sum(nil))
		})
	}
}

func BenchmarkMA53Available(b *testing.B) {
	for _, grouped := range []bool{false, true} {
		for _, n := range []int{0, 64, 1024} {
			b.Run(fmt.Sprintf("Grouped%t/N%d", grouped, n), func(b *testing.B) {
				l, m, _ := ma53Inventory(b, grouped, n)
				b.ReportAllocs()
				for b.Loop() {
					if ok, e := l.s.authAvailable(m); !ok || e != nil {
						b.Fatalf("availability=%t %v", ok, e)
					}
				}
			})
		}
	}
}

func BenchmarkMA53Cost(b *testing.B) {
	l, m, _ := ma53Inventory(b, true, 0)
	for _, n := range []int64{4096, 65536, 700001, 1 << 22} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if x, ok, e := l.s.AuthorityReadCost(m, 31, n); !ok || e != nil || x <= 0 {
					b.Fatalf("cost=%d ok=%t err=%v", x, ok, e)
				}
			}
		})
	}
}

func BenchmarkMA53Posting(b *testing.B) {
	for _, n := range []int{64, 1041, 65537, 260000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			original := ma53PostEntries(n)
			entries := make([]authSimilarityEntry, n)
			var out bytes.Buffer
			out.Grow(n*12 + 263000)
			b.ReportAllocs()
			for b.Loop() {
				out.Reset()
				copy(entries, original)
				if e := writeAuthSimilarityRun(&out, 53, entries); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}

func BenchmarkMA53OpenPosting(b *testing.B) {
	for _, n := range []int{64, 1041, 65537, 260000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			var out bytes.Buffer
			if err := writeAuthSimilarityRun(&out, 53, ma53PostEntries(n)); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for b.Loop() {
				r, e := openAuthSimilarityRun(bytes.NewReader(out.Bytes()), int64(out.Len()))
				if e != nil || int(r.count) != n {
					b.Fatalf("open: %v", e)
				}
			}
		})
	}
}

func BenchmarkMA53Copy(b *testing.B) {
	for _, n := range []int{64, 1024} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			l, _, content := ma53Inventory(b, true, n)
			b.ReportAllocs()
			i := 0
			for b.Loop() {
				i++
				key := fmt.Sprintf("copy/%08x", i)
				if _, m, e := l.s.CopyObject(CopyObjectRequest{SrcBucket: "b", SrcKey: "target", DstBucket: "b", DstKey: key}); e != nil || m.TotalLength != int64(len(content)) {
					b.Fatalf("copy len=%d err=%v", m.TotalLength, e)
				}
			}
		})
	}
}
