package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type lr49Fast func([]byte, int, bool, bool, []hcLz4z3Seq) ([]hcLz4z3Seq, bool)

var lr49Tests = []struct {
	name string
	fn   lr49Fast
}{
	{"stock", lr49_stock}, {"bound", lr49_bound}, {"shape", lr49_shape}, {"alias", lr49_alias}, {"combo", lr49_combined}, {"shapeAlias", lr49_shapeAlias},
}

func lr49File(t testing.TB, root, name string) []byte {
	t.Helper()
	x, e := os.ReadFile(filepath.Join(os.Getenv(root), name))
	if e != nil {
		t.Fatal(e)
	}
	return x
}
func lr49Prefix(f lr49Fast, plain []byte, seq []hcLz4z3Seq, acc int, u16, h4 bool) int {
	p, stop := f(plain, acc, u16, h4, seq)
	if stop {
		return len(p)
	}
	return hcLz4z3_commonPrefix(p, seq)
}

type lr49Fixture struct{ root, plain, wire string }

func lr49Fixtures(t testing.TB, root string) []lr49Fixture {
	var out []lr49Fixture
	for _, row := range strings.Split(strings.TrimSpace(string(lr49File(t, root, "manifest.tsv"))), "\n") {
		x := strings.Split(row, "\t")
		if x[0] == "lz4" {
			out = append(out, lr49Fixture{root, x[1], x[2]})
		}
	}
	return out
}
func lr49Read(t testing.TB, x lr49Fixture) ([]byte, []byte, []hcLz4z3Seq) {
	p, v := lr49File(t, x.root, x.plain), lr49File(t, x.root, x.wire)
	d, seq, e := hcLz4z3Decode(v, len(p), hcLz4z3Limits{})
	if e != nil || !bytes.Equal(d, p) {
		t.Fatalf("%s reference decode %v", x.wire, e)
	}
	return p, v, seq
}
func TestLR49CorpusExactWork(t *testing.T) {
	fmt.Println("lane\tnative_profiles\tcases\tstock_probes\tbound_probes\tcombo_probes\tstock_extend\tbound_extend\tcombo_extend\tstock_bytes\tbound_bytes\tcombo_bytes")
	for _, root := range []string{"LR49_FIT", "LR49_HELD"} {
		n, profiles := 0, 0
		var stock, bound, combo lr49Counter
		fs := lr49Fixtures(t, root)
		for row, x := range fs {
			p, v, seq := lr49Read(t, x)
			before := slices.Clone(seq)
			desc := [][2]bool{{len(p) < 65547, len(p) < 65547}, {false, false}, {len(p) < 65547, false}}
			asks := []int{1, 2, 8, 32, 64, 96, 127, 128, 4096}
			if row%23 == 0 {
				asks = hcLz4z3_accelSweep
			}
			for _, config := range desc {
				profiles++
				u16, h4 := config[0], config[1]
				for _, a := range asks {
					n++
					w, ws := lr49Count_stock(p, a, u16, h4, seq, &stock)
					_ = ws
					want := hcLz4z3_commonPrefix(w, seq)
					c, cs := lr49Count_bound(p, a, u16, h4, seq, &bound)
					q, qs := lr49Count_combined(p, a, u16, h4, seq, &combo)
					if hcLz4z3_commonPrefix(c, seq) != want || hcLz4z3_commonPrefix(q, seq) != want {
						t.Fatalf("%s %d %v instrument compare base=%d/%v bound=%d/%v combo=%d/%v", x.wire, a, config, want, ws, len(c), cs, len(q), qs)
					}
					for _, l := range lr49Tests[2:] {
						if got := lr49Prefix(l.fn, p, seq, a, u16, h4); got != want {
							t.Fatalf("%s %d %v variant %s: %d vs %d", x.wire, a, config, l.name, got, want)
						}
					}
					if want == len(seq) {
						z, e := hcLz4z3Build(p, q)
						if e != nil || !bytes.Equal(z, v) {
							t.Fatalf("%s exact prefix didn't rebuild original: %v", x.wire, e)
						}
					}
				}
			}
			if !slices.Equal(seq, before) {
				t.Fatalf("%s mutated immutable target", x.wire)
			}
		}
		fmt.Printf("%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", root, profiles, n, stock.probes, bound.probes, combo.probes, stock.extends, bound.extends, combo.extends, stock.matchBytes, bound.matchBytes, combo.matchBytes)
	}
}
func BenchmarkLR49Lanes(b *testing.B) {
	for _, x := range []lr49Fixture{{"LR49_FIT", "markdown32768.plain", "markdown32768.l10012.lzb"}, {"LR49_FIT", "typescript65535.plain", "typescript65535.l1.lzb"}, {"LR49_HELD", "sqlite65547.plain", "sqlite65547.l128.lzb"}, {"LR49_HELD", "goparser65546.plain", "goparser65546.l96.lzb"}} {
		p, _, seq := lr49Read(b, x)
		u16, h4 := len(p) < 65547, len(p) < 65547
		for _, l := range lr49Tests {
			b.Run(x.wire+"/"+l.name, func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					for _, acc := range hcLz4z3_accelSweep {
						lr49Prefix(l.fn, p, seq, acc, u16, h4)
					}
				}
			})
		}
	}
}
