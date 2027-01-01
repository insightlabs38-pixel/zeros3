package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"math/bits"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

type mask5400 struct {
	Station string
	Names   []string
	N       int64
	Valid   int64
	SHA256  string
	Packed  string
}
type interval5400 struct{ a, b int64 }

func loadMask5400(t *testing.T, p string) []mask5400 {
	t.Helper()
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	g, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer g.Close()
	var x struct{ Records []mask5400 }
	if e = json.NewDecoder(g).Decode(&x); e != nil {
		t.Fatal(e)
	}
	return x.Records
}
func oracleRuns5400(p []int64) []interval5400 {
	var out []interval5400
	for _, v := range p {
		if len(out) > 0 && out[len(out)-1].b == v {
			out[len(out)-1].b++
		} else {
			out = append(out, interval5400{v, v + 1})
		}
	}
	return out
}
func TestAdaptiveGRIBIntervalView5400(t *testing.T) {
	ctx := context.Background()
	root := os.Getenv("ZS_ROOT5400")
	masks := append(loadMask5400(t, filepath.Join(root, "studies/5399/out/validity-masks.json.gz")), loadMask5400(t, filepath.Join(root, "studies/5400/out/tlc-validity.json.gz"))...)
	if len(masks) != 50 {
		t.Fatal("actual masks", len(masks))
	}
	rng := rand.New(rand.NewPCG(5400, 42))
	var queries, points, valid, indexed, fallback int64
	var directoryBytes int64
	for _, m := range masks {
		raw, e := base64.StdEncoding.DecodeString(m.Packed)
		if e != nil {
			t.Fatal(e)
		}
		wantSHA, e := hex.DecodeString(m.SHA256)
		sum := sha256.Sum256(raw)
		if e != nil || !bytes.Equal(sum[:], wantSHA) {
			t.Fatal("actual mask identity", m.Station, m.N)
		}
		for i := range raw {
			raw[i] = bits.Reverse8(raw[i])
		}
		var p []int64
		for j := int64(0); j < m.N; j++ {
			if raw[j>>3]&(1<<uint(7-(j&7))) != 0 {
				p = append(p, j)
			}
		}
		if int64(len(p)) != m.Valid {
			t.Fatal("actual mask population")
		}
		points += m.N
		valid += m.Valid
		base, e := OpenGRIBBitmapIndex(ctx, raw, m.N, sha256.Sum256(raw), 512, int64(len(raw)), m.N, m.N/512)
		if e != nil {
			t.Fatal(e)
		}
		if base.PresentCount() != m.Valid || base.Points() != m.N {
			t.Fatal("base geometry")
		}
		auto, e := OpenGRIBBitmapIntervalView(ctx, base, math.MaxInt64)
		if e != nil {
			t.Fatal(e)
		}
		plain, e := OpenGRIBBitmapIntervalView(ctx, base, 0)
		if e != nil {
			t.Fatal(e)
		}
		if plain.DirectoryBytes() != 0 || auto.DirectoryBytes() > int64(len(raw)) {
			t.Fatal("directory budget")
		}
		if auto.indexed {
			indexed++
			directoryBytes += auto.DirectoryBytes()
			if auto.DirectoryBytes() != 16*int64(len(oracleRuns5400(p))) {
				t.Fatal("run count")
			}
		} else {
			fallback++
			if auto.DirectoryBytes() != 0 {
				t.Fatal("fallback memory")
			}
		}
		// Underlying constructor has retained its own copy.
		clear(raw)
		qs := [][2]int64{{0, m.Valid}, {0, 0}, {m.Valid, m.Valid}}
		for k := 0; k < 32; k++ {
			lo := rng.Int64N(m.Valid + 1)
			hi := min(m.Valid, lo+[]int64{1, 4, 64, 1024, m.Valid/2 + 1}[rng.IntN(5)])
			qs = append(qs, [2]int64{lo, hi})
		}
		for _, q := range qs {
			lo, hi := q[0], q[1]
			want := oracleRuns5400(p[lo:hi])
			for _, v := range []*GRIBBitmapIntervalView{auto, plain} {
				i := 0
				e := v.RankIntervals(ctx, lo, hi, int64(len(want)), func(a, b int64) error {
					if i >= len(want) || want[i] != (interval5400{a, b}) {
						t.Fatal("interval mismatch", m.Station, m.N, q, i, a, b)
					}
					i++
					return nil
				})
				if e != nil || i != len(want) {
					t.Fatal("interval completion", e, i, len(want))
				}
				queries++
			}
			if lo < hi {
				a, e := base.Select(lo)
				if e != nil || a != p[lo] {
					t.Fatal("parent select", e)
				}
				b, e := base.Select(hi - 1)
				if e != nil || b != p[hi-1] {
					t.Fatal("parent tail select", e)
				}
				a0, e := base.RankBefore(a)
				if e != nil || a0 != lo {
					t.Fatal("parent rank", a0, e)
				}
			}
		}
		if m.Valid > 0 {
			for _, v := range []*GRIBBitmapIntervalView{auto, plain} {
				calls := 0
				if e := v.RankIntervals(ctx, 0, 1, 0, func(a, b int64) error { calls++; return nil }); e == nil || calls != 0 {
					t.Fatal("budget refusal")
				}
				sentinel := errors.New("stop")
				if e := v.RankIntervals(ctx, 0, m.Valid, math.MaxInt64, func(a, b int64) error { return sentinel }); e != sentinel {
					t.Fatal("callback error", e)
				}
				cx, cancel := context.WithCancel(ctx)
				cancel()
				if e := v.RankIntervals(cx, 0, 1, 1, func(a, b int64) error { t.Fatal("canceled callback"); return nil }); !errors.Is(e, context.Canceled) {
					t.Fatal("cancel", e)
				}
				if e := v.RankIntervals(ctx, -1, 1, 1, func(a, b int64) error { return nil }); e == nil {
					t.Fatal("negative bound")
				}
			}
		}
	}
	if queries != 3500 || indexed == 0 || fallback == 0 {
		t.Fatal("coverage", queries, indexed, fallback)
	}
	t.Logf("actual masks=%d points=%d present=%d exact rank-interval calls=%d indexed=%d fallback=%d retained directory=%d", len(masks), points, valid, queries, indexed, fallback, directoryBytes)
}
func TestGRIBIntervalBoundaries5400(t *testing.T) {
	ctx := context.Background()
	for n := int64(0); n <= 130; n++ {
		for _, pat := range []byte{0, 0xff, 0xaa, 0x81, 0x1f, 0xe0} {
			raw := bytes.Repeat([]byte{pat}, int((n+7)/8))
			if n&7 != 0 {
				raw[len(raw)-1] &= 0xff << uint(8-(n&7))
			}
			var p []int64
			for j := int64(0); j < n; j++ {
				if raw[j>>3]&(1<<uint(7-(j&7))) != 0 {
					p = append(p, j)
				}
			}
			b, e := OpenGRIBBitmapIndex(ctx, raw, n, sha256.Sum256(raw), 8, int64(len(raw)), n, n/8)
			if e != nil {
				t.Fatal(n, pat, e)
			}
			for _, max := range []int64{0, 16, 128} {
				v, e := OpenGRIBBitmapIntervalView(ctx, b, max)
				if e != nil {
					t.Fatal(e)
				}
				for i := 0; i <= len(p); i++ {
					for _, j := range []int{i, min(len(p), i+1), len(p)} {
						want := oracleRuns5400(p[i:j])
						var got []interval5400
						e := v.RankIntervals(ctx, int64(i), int64(j), int64(len(want)), func(a, b int64) error { got = append(got, interval5400{a, b}); return nil })
						if e != nil || len(got) != len(want) {
							t.Fatal(n, i, j, e)
						}
						for k := range want {
							if got[k] != want[k] {
								t.Fatal("boundary", n, pat, i, j, got, want)
							}
						}
					}
				}
			}
		}
	}
	raw := bytes.Repeat([]byte{0xaa}, 64)
	base, e := OpenGRIBBitmapIndex(ctx, raw, 512, sha256.Sum256(raw), 64, 64, 512, 8)
	if e != nil {
		t.Fatal(e)
	}
	for _, budget := range []int64{0, 1024} {
		v, e := OpenGRIBBitmapIntervalView(ctx, base, budget)
		if e != nil {
			t.Fatal(e)
		}
		cx, cancel := context.WithCancel(ctx)
		calls := 0
		e = v.RankIntervals(cx, 0, base.PresentCount(), math.MaxInt64, func(a, b int64) error { calls++; cancel(); return nil })
		if !errors.Is(e, context.Canceled) || calls != 1 {
			t.Fatal("midstream cancel", calls, e)
		}
	}
	if _, e := OpenGRIBBitmapIntervalView(ctx, base, -1); e == nil {
		t.Fatal("negative directory")
	}
	if _, e := OpenGRIBBitmapIntervalView(ctx, nil, 1); e == nil {
		t.Fatal("nil source")
	}
}
