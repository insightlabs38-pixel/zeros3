package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Align exact command tuples at decoded-byte frontiers. A matched command
// retains its producer kind/form, length and offset without spelling it twice.
func lr57Aligned(a, z []repSNCmd) []bool {
	flags := make([]bool, len(a))
	var pos, other, j uint64
	for i, c := range a {
		for j < uint64(len(z)) && other < pos {
			other += uint64(z[j].Len)
			j++
		}
		flags[i] = j < uint64(len(z)) && other == pos && z[j] == c
		pos += uint64(c.Len)
	}
	return flags
}
func lr57CorrectEncode(real, guess []repSNCmd, id uint8) ([]byte, int) {
	f := lr57Aligned(real, guess)
	p := []byte{id}
	p = binary.AppendUvarint(p, uint64(len(real)))
	matched := 0
	for i := 0; i < len(real); {
		j := i + 1
		for j < len(real) && f[j] == f[i] {
			j++
		}
		n := uint64(j-i) << 1
		if f[i] {
			n++
			matched += j - i
		}
		p = binary.AppendUvarint(p, n)
		if !f[i] {
			x := repSNMarshal(real[i:j])
			p = binary.AppendUvarint(p, uint64(len(x)))
			p = append(p, x...)
		}
		i = j
	}
	return p, matched
}
func lr57CorrectDecode(p []byte, guess []repSNCmd, total int) ([]repSNCmd, error) {
	return lr57CorrectDecodeMode(p, guess, total, false)
}
func lr57CorrectDecodeMode(p []byte, guess []repSNCmd, total int, direct bool) ([]repSNCmd, error) {
	e := fmt.Errorf("invalid LR57 correction")
	if len(p) == 0 {
		return nil, e
	}
	p = p[1:]
	n, k := binary.Uvarint(p)
	if k <= 0 || n > 1<<22 || n > uint64(total) {
		return nil, e
	}
	p = p[k:]
	cs := make([]repSNCmd, 0, n)
	var pos, other, j uint64
	for len(p) > 0 && uint64(len(cs)) < n {
		h, z := binary.Uvarint(p)
		if z <= 0 || h>>1 == 0 || h>>1 > n-uint64(len(cs)) {
			return nil, e
		}
		p = p[z:]
		if h&1 == 1 {
			for i := uint64(0); i < h>>1; i++ {
				for j < uint64(len(guess)) && other < pos {
					other += uint64(guess[j].Len)
					j++
				}
				if j >= uint64(len(guess)) || other != pos {
					return nil, e
				}
				c := guess[j]
				cs = append(cs, c)
				pos += uint64(c.Len)
			}
		} else {
			m, w := binary.Uvarint(p)
			if w <= 0 || m > uint64(len(p)-w) {
				return nil, e
			}
			p = p[w:]
			q := p[:m]
			raw := q
			p = p[m:]
			if direct {
				x, add, err := lr57AppendChecked(cs, raw, h>>1, uint64(total)-pos)
				if err != nil {
					return nil, err
				}
				cs = x
				pos += add
				continue
			}
			// Sum the canonical command spans before the strict native parser.
			var sum uint64
			for len(q) > 0 {
				l, k := binary.Uvarint(q)
				if k <= 0 || l>>3 == 0 {
					return nil, e
				}
				q = q[k:]
				sum += l >> 3
				code := l & 7
				if sum > uint64(total)-pos {
					return nil, e
				}
				if code >= 1 && code <= 3 {
					_, k = binary.Uvarint(q)
					if k <= 0 {
						return nil, e
					}
					q = q[k:]
				}
			}
			a, err := repSNUnmarshal(raw, int64(sum), repSNLimits{})
			if err != nil || uint64(len(a)) != h>>1 {
				return nil, e
			}
			cs = append(cs, a...)
			pos += sum
		}
	}
	if len(p) != 0 || uint64(len(cs)) != n || pos != uint64(total) {
		return nil, e
	}
	return cs, nil
}
func TestLR57Corrections(t *testing.T) {
	root := os.Getenv("LR57_CORPUS")
	fs, e := filepath.Glob(filepath.Join(root, "*", "*"))
	if e != nil || len(fs) == 0 {
		t.Fatal(e)
	}
	out := os.Getenv("LR57_CORRECTIONS")
	for _, f := range fs {
		typ := filepath.Base(filepath.Dir(f))
		name := filepath.Base(f)
		if typ == "arrow" || typ == "sst" {
			continue
		}
		orig, e := os.ReadFile(filepath.Join(f, "block.snappy"))
		if e != nil {
			t.Fatal(e)
		}
		d, real, e := repSNParse(orig, repSNLimits{})
		if e != nil {
			t.Fatal(e)
		}
		kind := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
		_, record, e := kind.Analyze(orig, int64(len(d)))
		if e != nil {
			t.Fatal(e)
		}
		if typ == "physical_s2" && record.ID != repPQCompSnapCmds {
			continue
		}
		for _, mode := range ma96Modes {
			st := time.Now()
			profile := repSNEncodeFragments(d, repPQsnapEncoder(mode))
			_, guess, e := repSNParse(profile, repSNLimits{})
			if e != nil {
				t.Fatal(e)
			}
			b, hits := lr57CorrectEncode(real, guess, mode)
			encns := time.Since(st).Nanoseconds()
			st = time.Now()
			predicted := repSNEncodeFragments(d, repPQsnapEncoder(b[0]))
			_, fresh, e := repSNParse(predicted, repSNLimits{})
			if e != nil {
				t.Fatal(e)
			}
			c, e := lr57CorrectDecode(b, fresh, len(d))
			var p bytes.Buffer
			fast, er := lr57CommandsOnly(predicted, repSNLimits{})
			fc, ferr := lr57CorrectDecodeMode(b, fast, len(d), true)
			if er != nil || ferr != nil || !bytes.Equal(repSNMarshal(fc), repSNMarshal(c)) {
				t.Fatal("optimized correction", typ, name, mode, er, ferr)
			}
			if e != nil || !bytes.Equal(repSNMarshal(c), repSNMarshal(real)) || repSNReplay(&p, d, c) != nil || !bytes.Equal(p.Bytes(), orig) {
				t.Fatal(typ, name, mode, e)
			}
			ns := time.Since(st).Nanoseconds()
			if e = os.WriteFile(filepath.Join(out, fmt.Sprintf("%s__%s__%d.bin", typ, name, mode)), b, 0644); e != nil {
				t.Fatal(e)
			}
			fmt.Printf("fixup\t%s\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", typ, name, mode, len(real), hits, len(b), len(repSNMarshal(real)), encns, ns)
		}
	}
}

var lr57CorrectionSink int

func BenchmarkLR57Correction(b *testing.B) {
	for _, k := range [][2]string{
		{"s2", "s2better-fare.snappy"}, {"s2", "s2better-mixed.snappy"}, {"s2", "s2best-pressure.snappy"},
		{"s2_holdout", "held-best-green25-trip_distance.f64-0.snappy"}, {"s2_holdout", "held-better-TC-part-0.f32-0.snappy"},
		{"physical_s2", "00-0000"}, {"physical_s2", "06-0005"},
	} {
		p := filepath.Join(os.Getenv("LR57_CORPUS"), k[0], k[1])
		d, e := os.ReadFile(filepath.Join(p, "body.bin"))
		if e != nil {
			b.Fatal(e)
		}
		orig, e := os.ReadFile(filepath.Join(p, "block.snappy"))
		if e != nil {
			b.Fatal(e)
		}
		wire, e := os.ReadFile(filepath.Join(p, "recipe.bin"))
		if e != nil {
			b.Fatal(e)
		}
		fix, e := os.ReadFile(filepath.Join(os.Getenv("LR57_CORRECTIONS"), k[0]+"__"+k[1]+"__4.bin"))
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			b.Fatal(e)
		}
		for _, mode := range []string{"row", "correction", "direct"} {
			b.Run(fmt.Sprintf("%s/%s/%s", k[0], k[1], mode), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(orig)))
				z := repPQNewCompressor(repPQCodecSnappy, repPQLimits{})
				rec := repPQCompRec{ID: repPQCompSnapCmds, Cmds: wire}
				for b.Loop() {
					if mode == "row" {
						v, e := z.Replay(rec, d)
						if e != nil {
							b.Fatal(e)
						}
						lr57CorrectionSink += len(v)
					} else {
						guess := repSNEncodeFragments(d, repPQsnapEncoder(fix[0]))
						var cs []repSNCmd
						var e error
						if mode == "direct" {
							cs, e = lr57CommandsOnly(guess, repSNLimits{})
						} else {
							_, cs, e = repSNParse(guess, repSNLimits{})
						}
						if e != nil {
							b.Fatal(e)
						}
						c, e := lr57CorrectDecodeMode(fix, cs, len(d), mode == "direct")
						if e != nil {
							b.Fatal(e)
						}
						var out bytes.Buffer
						if e = repSNReplay(&out, d, c); e != nil {
							b.Fatal(e)
						}
						lr57CorrectionSink += out.Len()
					}
				}
			})
		}
	}
}
