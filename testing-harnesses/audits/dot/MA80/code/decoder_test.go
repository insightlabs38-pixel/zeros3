package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type ma80Decoder func([]byte, int, *hcBrotliz3Trace) ([]byte, error)

var ma80Lanes = []struct {
	name string
	fn   ma80Decoder
}{
	{"stock", ma80_stock}, {"trace", ma80_trace}, {"bulk", ma80_bulk}, {"expand", ma80_expand}, {"size", ma80_size}, {"tree", ma80_tree}, {"lens", ma80_lens}, {"combined", ma80_combined}, {"compact", ma80_compact}, {"expandguard", ma80_expandguard}, {"small", ma80_small}, {"release", ma80_release},
}

func ma80File(t testing.TB, key, n string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv(key), n))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestMA80RFCReferenceDictionary(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	got := hcBrotliz3_theDict.Load()
	want := ma80File(t, "MA80_CORPUS", "reference.dictionary")
	if !bytes.Equal(got.data, want) || len(got.data) != 122784 {
		t.Fatal("embedded image differs from libbrotli")
	}
	xy := strings.Fields(string(ma80File(t, "MA80_CORPUS", "reference.layout")))
	for i := 4; i <= 24; i++ {
		a, _ := strconv.Atoi(xy[i])
		b, _ := strconv.Atoi(xy[32+i])
		if int(got.sizeBits[i]) != a || int(got.offsets[i]) != b {
			t.Fatalf("dictionary layout %d", i)
		}
	}
	fmt.Printf("dictionary bytes=%d sha256=%x layout=21 word-length buckets\n", len(want), sha256.Sum256(want))
}
func TestMA80ExactDecoderPanels(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	cases := 0
	trial := func(v, w []byte, name string) {
		cases++
		var stock hcBrotliz3Trace
		out, e := ma80_stock(v, len(w), &stock)
		if e != nil || !bytes.Equal(out, w) {
			t.Fatalf("%s stock/full/reference %v", name, e)
		}
		if strings.HasSuffix(name, ".br") && !strings.Contains(name, ".q") {
			fmt.Printf("%s compressed=%d body=%d trace=%d blocks=%d markers=%d\n", name, len(v), len(w), len(stock.Cmds), len(stock.Blocks), len(stock.Markers))
		}
		for _, l := range ma80Lanes[1:] {
			var tr hcBrotliz3Trace
			got, e := l.fn(v, len(w), &tr)
			if e != nil || !bytes.Equal(w, got) || !reflect.DeepEqual(tr, stock) {
				t.Fatalf("%s/%s valid trace %v", name, l.name, e)
			}
			if l.name == "compact" || l.name == "trace" || l.name == "combined" || l.name == "release" {
				got, e = l.fn(v, len(w), nil)
				if e != nil || !bytes.Equal(w, got) {
					t.Fatalf("%s/%s untraced %v", name, l.name, e)
				}
			}
		}
		for _, limit := range []int{max(0, len(w)-1), len(w) / 2} {
			var st hcBrotliz3Trace
			a, e := ma80_stock(v, limit, &st)
			for _, l := range ma80Lanes[1:] {
				var tr hcBrotliz3Trace
				b, f := l.fn(v, limit, &tr)
				if e != f || !bytes.Equal(a, b) || !reflect.DeepEqual(st, tr) {
					t.Fatalf("%s/%s limit %d e=%v f=%v", name, l.name, limit, e, f)
				}
			}
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(string(ma80File(t, "MA80_LR_FIXTURES", "manifest.tsv"))), "\n") {
		f := strings.Split(line, "\t")
		if f[0] == "br" {
			trial(ma80File(t, "MA80_LR_FIXTURES", f[2]), ma80File(t, "MA80_LR_FIXTURES", f[1]), f[2])
		}
	}
	for _, line := range strings.Split(strings.TrimSpace(string(ma80File(t, "MA80_CORPUS", "additional.tsv"))), "\n") {
		f := strings.Split(line, "\t")
		trial(ma80File(t, "MA80_CORPUS", f[1]), ma80File(t, "MA80_CORPUS", f[0]), f[1])
	}
	fmt.Println("independent exact decoder panels", cases)
}
func BenchmarkMA80(b *testing.B) {
	if e := hcBrotliEnsureDict(); e != nil {
		b.Fatal(e)
	}
	for _, n := range []string{"random-stored", "repeat-period1", "repeat-period17", "long-ts", "long-ts-q11", "narrow-window", "dictionary-text", "metadata-flush"} {
		src := ma80File(b, "MA80_CORPUS", n+".br")
		p := ma80File(b, "MA80_CORPUS", n+".plain")
		for _, l := range ma80Lanes {
			if n != "long-ts" && (l.name == "size" || l.name == "tree" || l.name == "lens") && !strings.Contains(n, "text") && !strings.Contains(n, "q11") {
				continue
			}
			b.Run(n+"/"+l.name, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(p)))
				for i := 0; i < b.N; i++ {
					var tr hcBrotliz3Trace
					traced := &tr
					if l.name == "trace" || l.name == "combined" || l.name == "compact" || l.name == "release" {
						traced = nil
					}
					z, e := l.fn(src, len(p), traced)
					if e != nil || len(z) != len(p) {
						b.Fatal(e)
					}
				}
			})
		}
	}
}

func BenchmarkMA80SelectedTraced(b *testing.B) {
	if e := hcBrotliEnsureDict(); e != nil {
		b.Fatal(e)
	}
	for _, n := range []string{"random-stored", "long-ts", "dictionary-text", "metadata-flush", "repeat-period1"} {
		src := ma80File(b, "MA80_CORPUS", n+".br")
		p := ma80File(b, "MA80_CORPUS", n+".plain")
		for _, x := range []struct {
			name string
			fn   ma80Decoder
		}{{"stock", ma80_stock}, {"release", ma80_release}} {
			b.Run(n+"/"+x.name, func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(p)))
				for i := 0; i < b.N; i++ {
					var tr hcBrotliz3Trace
					d, e := x.fn(src, len(p), &tr)
					if e != nil || len(d) != len(p) {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
