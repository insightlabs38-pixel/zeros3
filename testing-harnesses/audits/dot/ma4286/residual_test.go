package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
	"time"
)

var ma4286Mode = func() uint8 {
	v, _ := strconv.ParseUint(os.Getenv("ZEROS3_MA4286_MODE"), 10, 8)
	return uint8(v)
}()

func TestMA4286ResidualModes(t *testing.T) {
	start := ma4286Mode
	defer func() { ma4286Mode = start }()
	d := os.Getenv("ZEROS3_MA4254_DIR")
	m, e := os.ReadFile(filepath.Join(d, "manifest.json"))
	mustOK(t, e)
	var marks []struct {
		Family, Role, File, Sha256, Dtype string
		Step, Count                       int
	}
	mustOK(t, json.Unmarshal(m, &marks))
	real := func(family string) [][]byte {
		t.Helper()
		var all [][]byte
		for _, r := range marks {
			if r.Family != family || r.Role != "attention" {
				continue
			}
			b, e := os.ReadFile(filepath.Join(d, "data", r.File))
			mustOK(t, e)
			if len(b) != r.Count || fmt.Sprintf("%x", sha256.Sum256(b)) != r.Sha256 {
				t.Fatal("input identity", r.File)
			}
			all = append(all, b)
		}
		if len(all) != 3 {
			t.Fatal("need three pinned history rows", family, len(all))
		}
		return all
	}
	edge := func(w, n, seed int) []byte {
		p := make([]byte, w*n)
		x := uint32(seed)
		for i := range n {
			x = x*1664525 + 1013904223
			f32 := []uint32{0, 0x80000000, 1, 0x7f800000, 0xff800000, 0x7fc00000, 0x7fc00001, 0xffc01234}
			f16 := []uint32{0, 0x8000, 1, 0x7c00, 0xfc00, 0x7e00, 0x7e01, 0xfeff}
			v := x
			if i%16 < 8 {
				if w == 4 {
					v = f32[i%8]
				} else {
					v = f16[i%8]
				}
			}
			ncNumcorePutLE(p, w, i, v)
		}
		return p
	}
	for _, p := range []struct {
		name string
		dt   ncNumcoreDType
		hist [][]byte
	}{
		{"pythia-f32", ncNumcoreDF32, real("pythia")},
		{"olmo-f32", ncNumcoreDF32, real("olmo")},
		{"f16-bit-edges", ncNumcoreDF16, [][]byte{edge(2, 65536, 5), edge(2, 65536, 9), edge(2, 65536, 13)}},
		{"bf16-bit-edges", ncNumcoreDBF16, [][]byte{edge(2, 65536, 35), edge(2, 65536, 39), edge(2, 65536, 43)}},
		{"f32-bit-edges", ncNumcoreDF32, [][]byte{edge(4, 65536, 17), edge(4, 65536, 21), edge(4, 65536, 25)}},
	} {
		t.Run(p.name, func(t *testing.T) {
			ctx := context.Background()
			cases := 0
			for _, n := range []int{1, 127, 4096, 65536} {
				w := p.dt.Width()
				for j := 1; j < len(p.hist); j++ {
					keep := p.hist[j-1][:n*w]
					next := p.hist[j][:n*w]
					base := func(_ context.Context, lo int64, m int) (ncNumcoreBase, error) {
						if lo != 0 || m != n {
							return ncNumcoreBase{}, io.ErrUnexpectedEOF
						}
						return ncNumcoreBase{DT: p.dt, Data: keep}, nil
					}
					td := ncNumcoreTDir{DT: p.dt, Len: int64(n * w), Cols: int64(n), Win: int64(n)}
					r := ncNumcoreMakeResidual(ncNumcoreRKey, w, next, keep)
					encoded := ncNumcoreNRCEncode(p.dt, r, keep)
					wd := ncNumcoreWDir{Mode: ncNumcoreMPred, Coder: ncNumcoreCNRC, PLen: int64(len(encoded))}
					for _, sz := range []int{len(encoded), len(encoded) - 1, 0} {
						if sz < 0 {
							continue
						}
						std := bytes.Repeat([]byte{0xed}, n*w)
						x := wd
						x.PLen = int64(sz)
						se := ma4286StockRebuild(ctx, &td, &x, 0, encoded[:sz], std, base, nil)
						if sz == len(encoded) && (se != nil || !bytes.Equal(std, next)) {
							t.Fatal("incumbent encoding was not exact", p.name, n, se)
						}
						for v := range uint8(4) {
							ma4286Mode = v
							got := bytes.Repeat([]byte{0xed}, n*w)
							hash0 := sha256.Sum256(keep)
							e := ncNumcore_rebuild(ctx, &td, &x, 0, encoded[:sz], got, base, nil)
							if fmt.Sprint(e) != fmt.Sprint(se) || !bytes.Equal(got, std) || sha256.Sum256(keep) != hash0 {
								t.Fatal("rebuild or immutable base differs", p.name, n, sz, v, e, se)
							}
							cases++
						}
					}
					if n != 65536 || j != 1 {
						continue
					}
					loops, trials := 32, 6
					if testRace {
						loops, trials = 4, 1
					}
					for r := range trials {
						for k := range 4 {
							v := uint8((r + k) & 3)
							ma4286Mode = v
							dst := make([]byte, len(next))
							runtime.GC()
							var b, a runtime.MemStats
							runtime.ReadMemStats(&b)
							begin := time.Now()
							for range loops {
								mustOK(t, ncNumcore_rebuild(ctx, &td, &wd, 0, encoded, dst, base, nil))
							}
							ns := time.Since(begin).Nanoseconds()
							runtime.ReadMemStats(&a)
							if !bytes.Equal(dst, next) {
								t.Fatal("sample result differs")
							}
							t.Logf("MA4286 direct name=%s round=%d arm=%d loops=%d ns=%d alloc=%d", p.name, r, v, loops, ns, a.TotalAlloc-b.TotalAlloc)
						}
					}
				}
			}
			t.Logf("MA4286 exact name=%s cases=%d", p.name, cases)
		})
	}
	// Narrowed prediction must keep widening and the exact previous output.
	n := 4096
	p, nxt := edge(2, n, 29), edge(2, n, 33)
	want := ncNumcoreWiden(nxt, ncNumcoreDF16)
	resid := ncNumcoreMakeResidual(ncNumcoreRKey, 2, nxt, p)
	wire := ncNumcoreNRCEncode(ncNumcoreDF16, resid, p)
	bf := func(context.Context, int64, int) (ncNumcoreBase, error) {
		return ncNumcoreBase{DT: ncNumcoreDF16, Data: p}, nil
	}
	td := ncNumcoreTDir{DT: ncNumcoreDF32, Len: int64(n * 4), Win: int64(n)}
	wd := ncNumcoreWDir{Mode: ncNumcoreMPred, Coder: ncNumcoreCNRC, Narrow: ncNumcoreDF16, PLen: int64(len(wire))}
	for v := range uint8(4) {
		ma4286Mode = v
		out := make([]byte, n*4)
		mustOK(t, ncNumcore_rebuild(context.Background(), &td, &wd, 0, wire, out, bf, nil))
		if !bytes.Equal(out, want) {
			t.Fatal("narrowed prediction differs", v)
		}
	}
}

func TestMA4286WindowMix(t *testing.T) {
	for _, f := range []string{"pythia", "olmo"} {
		vs, _ := ma4254Fixtures(t, os.Getenv("ZEROS3_MA4254_DIR"), f)
		path := filepath.Join(os.Getenv("ZEROS3_MA4254_STORES"), f)
		l := &authLab{t: t, dir: path, want: map[string][]byte{}}
		l.open()
		want, e := os.ReadFile(path + ".record.sha256")
		mustOK(t, e)
		if ma4254Record(t, l.s, vs[1])+"\n" != string(want) {
			t.Fatal("record bytes differ")
		}
		c := l.s.newAuthBgCtx()
		b, _, e := c.body(sha256.Sum256(vs[1]), int64(len(vs[1])), 1)
		mustOK(t, e)
		zn, ok := b.(*authZN7Body)
		if !ok {
			t.Fatal("not native numeric")
		}
		total, nrc, into, view := 0, 0, 0, 0
		for _, td := range zn.obj.T {
			for _, wd := range td.W {
				total++
				if wd.Mode == ncNumcoreMPred && wd.Coder == ncNumcoreCNRC {
					nrc++
					if wd.Narrow == 0 {
						into++
						if td.P == nil {
							view++
						}
					}
				}
			}
		}
		c.close()
		l.close()
		t.Logf("MA4286 mix family=%s windows=%d nrc=%d exact_dtype_nrc=%d no_predictor=%d", f, total, nrc, into, view)
	}
}
