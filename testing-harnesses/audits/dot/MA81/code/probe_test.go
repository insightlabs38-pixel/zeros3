package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ma81File(t testing.TB, root, name string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv(root), name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestMA81External(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	n := 0
	for _, row := range strings.Split(strings.TrimSpace(string(ma81File(t, "MA81_LR", "manifest.tsv"))), "\n") {
		a := strings.Split(row, "\t")
		if a[0] != "br" {
			continue
		}
		v, w := ma81File(t, "MA81_LR", a[2]), ma81File(t, "MA81_LR", a[1])
		d, tr, e := hcBrotliz3DecodeTrace(v, len(w))
		if e != nil || !bytes.Equal(d, w) {
			t.Fatalf("%s native decode %v", a[2], e)
		}
		recipe, ok := hcBrotliz3Derive(v, d, tr, 0)
		if ok {
			r, e := recipe.Replay(w)
			if e != nil || !bytes.Equal(r, v) {
				t.Fatalf("%s exact replay %v", a[2], e)
			}
		}
		if ok {
			fmt.Printf("receipt\t%s\t%x\n", a[2], recipe.Marshal())
		} else {
			fmt.Printf("receipt\t%s\tmiss\n", a[2])
		}
		n++
	}
	fmt.Println("independent capture/reference stream cells", n)
}
func TestMA81EncoderOutputs(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	plain := ma81File(t, "MA81_LR", "typescript.full")
	other := ma81File(t, "MA81_LR", "jquery.full")
	for _, n := range []int{0, 8192, 65535, 65536, len(plain)} {
		for _, q := range []int{5, 7, 9} {
			for _, w := range []int{17, 22} {
				b := plain[:n]
				v, e := hcBrotliz3Encode(b, q, w)
				if e != nil {
					t.Fatal(e)
				}
				d, e := hcBrotliz3Decode(v, len(b))
				if e != nil || !bytes.Equal(d, b) {
					t.Fatalf("%d/%d/%d one shot %v", n, q, w, e)
				}
				fmt.Printf("receipt\tone-shot-%d-%d-%d\t%x\n", n, q, w, sha256.Sum256(v))
				r := hcBrotliz3Recipe{Quality: q, LgWin: w, BigHint: q%2 == 1, Legacy: w == 17, LgBlock: 16, Flushes: []uint64{uint64(n / 3), uint64(n)}}
				v, e = r.Replay(b)
				if e != nil {
					t.Fatal(e)
				}
				d, e = hcBrotliz3Decode(v, len(b))
				if e != nil || !bytes.Equal(d, b) {
					t.Fatalf("%d/%d/%d flush %v", n, q, w, e)
				}
				fmt.Printf("receipt\tflush-%d-%d-%d\t%x\n", n, q, w, sha256.Sum256(v))
			}
		}
	}
	// Multiple meta-blocks with real input and several deliberate flush positions.
	for _, pair := range []struct {
		n    string
		data []byte
	}{{"typescript", plain}, {"js", other}} {
		var out bytes.Buffer
		st, e := hcBrotliz3NewStream(hcBrotliz3Params{Quality: 9, LgWin: 17, LgBlock: 16, SizeHint: 1 << 20}, &out)
		if e != nil {
			t.Fatal(e)
		}
		for off := 0; off < len(pair.data); {
			end := min(off+18731, len(pair.data))
			if e = st.Write(hcBrotliz3OpFlush, pair.data[off:end]); e != nil {
				t.Fatal(e)
			}
			off = end
		}
		if e = st.Finish(); e != nil {
			t.Fatal(e)
		}
		st.Close()
		d, e := hcBrotliz3Decode(out.Bytes(), len(pair.data))
		if e != nil || !bytes.Equal(d, pair.data) {
			t.Fatalf("%s many blocks %v", pair.n, e)
		}
		fmt.Printf("receipt\tmany-%s\t%x\n", pair.n, sha256.Sum256(out.Bytes()))
	}
}

type ma81Sink struct {
	mode  string
	calls int
}

var ma81Stop = errors.New("fixture sink stopped")

func (s *ma81Sink) Write(b []byte) (int, error) {
	s.calls++
	if s.mode == "short" {
		return len(b) - 1, nil
	}
	return 0, ma81Stop
}
func TestMA81Writer(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	p := ma81File(t, "MA81_MA80", "long-ts.plain")
	for _, mode := range []string{"stop", "short"} {
		w := &ma81Sink{mode: mode}
		s, e := hcBrotliz3NewStream(hcBrotliz3Params{Quality: 7, LgWin: 17, LgBlock: 16}, w)
		if e != nil {
			t.Fatal(e)
		}
		e = s.Write(hcBrotliz3OpFinish, p)
		if os.Getenv("MA81_EXPECT_WRITER") == "1" {
			want := ma81Stop
			if mode == "short" {
				want = io.ErrShortWrite
			}
			if e != want || s.e.inputPos >= len(p)-3*65536 || w.calls != 1 {
				t.Fatalf("fail-closed %s pos=%d/%d err=%v calls=%d", mode, s.e.inputPos, len(p), e, w.calls)
			}
			if e2 := s.Finish(); e2 != e {
				t.Fatalf("subsequent finish %v vs %v", e2, e)
			}
		}
		fmt.Printf("sink\t%s\tinput=%d/%d\tcalls=%d\terror=%v\n", mode, s.e.inputPos, len(p), w.calls, e)
		s.Close()
	}
}
func TestMA81BitOracle(t *testing.T) {
	rng := rand.New(rand.NewSource(20011))
	for k := 0; k < 128; k++ {
		var w hcBrotliz3_bitWriter
		var expected []byte
		pos := 0
		for m := 0; m < 71; m++ {
			n := uint(rng.Intn(58))
			v := rng.Uint64() & (uint64(1)<<n - 1)
			for i := uint(0); i < n; i++ {
				if pos&7 == 0 {
					expected = append(expected, 0)
				}
				expected[pos/8] |= byte((v>>i)&1) << uint(pos&7)
				pos++
			}
			w.write(n, v)
			if m%17 == 0 {
				w.align()
				pos = (pos + 7) &^ 7
			}
		}
		w.align()
		if !bytes.Equal(expected, w.buf) {
			t.Fatalf("bit writer case %d", k)
		}
	}
}
func BenchmarkMA81Probe(b *testing.B) {
	if e := hcBrotliEnsureDict(); e != nil {
		b.Fatal(e)
	}
	for _, n := range []string{"jquery32768.q7.br", "jquery32768.q11.br", "markdown32768.q9.br", "markdown65536.q11.br", "machine8192.q7.br"} {
		v := ma81File(b, "MA81_LR", n)
		d, tr, e := hcBrotliz3DecodeTrace(v, 1<<20)
		if e != nil {
			b.Fatal(e)
		}
		b.Run(n, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(d)))
			for i := 0; i < b.N; i++ {
				hcBrotliz3Derive(v, d, tr, 0)
			}
		})
	}
}
func BenchmarkMA81Encode(b *testing.B) {
	if e := hcBrotliEnsureDict(); e != nil {
		b.Fatal(e)
	}
	x := ma81File(b, "MA81_LR", "typescript.full")
	for _, n := range []int{8188, 65536, len(x)} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, e := hcBrotliz3Encode(x[:n], 7, 20); e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
