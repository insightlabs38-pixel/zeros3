package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func lr48File(t testing.TB, name string) []byte {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(os.Getenv("LR48_FIXTURES"), name))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func lr48OracleLZ(plain []byte, seqs []hcLz4z3Seq) int {
	n := len((hcLz4z3Recipe{Kind: hcLz4z3KindExplicit, Seqs: seqs}).Marshal())
	check := func(id, a int) {
		k, ok := hcLz4z3_predictPrefix(id, plain, a, seqs)
		if !ok {
			return
		}
		if k == len(seqs) {
			n = min(n, len((hcLz4z3Recipe{Kind: hcLz4z3KindPredicted, Pred: id, Accel: a}).Marshal()))
			return
		}
		if k > 0 {
			n = min(n, len((hcLz4z3Recipe{Kind: hcLz4z3KindHybrid, Pred: id, Accel: a, Prefix: k, Seqs: seqs[k:]}).Marshal()))
		}
	}
	for _, id := range []int{hcLz4z3PredDefault, hcLz4z3PredContinue, hcLz4z3PredDefault5} {
		for _, a := range hcLz4z3_accelSweep {
			check(id, a)
		}
	}
	check(hcLz4z3PredPierrec, 1)
	for a := 3; a <= 12; a++ {
		check(hcLz4z3PredHC, a)
	}
	return n
}

func TestLR48ExternalExact(t *testing.T) {
	if e := hcBrotliEnsureDict(); e != nil {
		t.Fatal(e)
	}
	fmt.Println("codec\tobject\tcompressed\tplain\tstock_work_or_recipe\ttrial_work_or_recipe\tmode")
	for _, line := range strings.Split(strings.TrimSpace(string(lr48File(t, "manifest.tsv"))), "\n") {
		f := strings.Split(line, "\t")
		payload, plain := lr48File(t, f[2]), lr48File(t, f[1])
		q, _ := strconv.Atoi(f[3])
		switch f[0] {
		case "br":
			// Exact producer window is parsed from bytes; expected plain checked independently.
			dec, tr, e := hcBrotliz3DecodeTrace(payload, len(plain))
			if e != nil || !bytes.Equal(plain, dec) {
				t.Fatalf("%s decode %v", f[2], e)
			}
			ac, bc := 0, 0
			a, ok1 := lr48stockBR(&ac, payload, plain, tr, 0)
			b, ok2 := lr48trialBR(&bc, payload, plain, tr, 0)
			if ok1 != ok2 || !reflect.DeepEqual(a, b) {
				t.Fatalf("%s changed first recipe: %v %v", f[2], a, b)
			}
			mode := "miss"
			if ok2 {
				mode = "hit"
				z, e := b.Replay(plain)
				if e != nil || !bytes.Equal(z, payload) {
					t.Fatalf("%s replay %v", f[2], e)
				}
			}
			if q >= 5 && q <= 9 && !ok2 {
				mode = "supported-profile-miss"
			}
			fmt.Printf("br\t%s\t%d\t%d\t%d\t%d\t%s\n", f[2], len(payload), len(plain), ac, bc, mode)
		case "lz4":
			dec, seq, e := hcLz4z3Decode(payload, len(plain), hcLz4z3Limits{})
			if e != nil || !bytes.Equal(plain, dec) {
				t.Fatalf("%s decode %v", f[2], e)
			}
			a, b := lr48StockLZ(plain, seq, true), lr48TrialLZ(plain, seq, true)
			al, bl := len(a.Marshal()), len(b.Marshal())
			// Sample full oracle across all sizes and encoders; includes the high-acceleration width boundaries.
			if (q == 128 || q == 256 || q == 10012) && lr48OracleLZ(plain, seq) != bl {
				t.Fatalf("%s minimum %d", f[2], bl)
			}
			if bl > al {
				t.Fatalf("%s larger recipe %d > %d", f[2], bl, al)
			}
			z, e := b.Replay(nil, plain, hcLz4z3Limits{})
			if e != nil || !bytes.Equal(z, payload) {
				t.Fatalf("%s replay %v", f[2], e)
			}
			fmt.Printf("lz4\t%s\t%d\t%d\t%d\t%d\t%d/%d\n", f[2], len(payload), len(plain), al, bl, a.Pred, b.Pred)
		case "frame":
			dec, rec, st, e := hcLz4z3AnalyzeFrames(payload, hcLz4z3Limits{})
			if e != nil || !bytes.Equal(dec, plain) {
				t.Fatalf("%s frame %v", f[2], e)
			}
			var z bytes.Buffer
			if e = hcLz4z3ReplayFrames(&z, rec, bytes.NewReader(dec), hcLz4z3Limits{}); e != nil || !bytes.Equal(z.Bytes(), payload) {
				t.Fatalf("%s frame replay %v", f[2], e)
			}
			fmt.Printf("frame\t%s\t%d\t%d\t%d\t%d\tlinked=%d\n", f[2], len(payload), len(plain), st.Blocks, len(rec), st.Linked)
		}
	}
}

func BenchmarkLR48Brotli(b *testing.B) {
	if e := hcBrotliEnsureDict(); e != nil {
		b.Fatal(e)
	}
	for _, name := range []string{"jquery32768.q11.br", "jquery32768.q7.br", "markdown65536.q11.br"} {
		payload := lr48File(b, name)
		plain, tr, e := hcBrotliz3DecodeTrace(payload, 1<<20)
		if e != nil {
			b.Fatal(e)
		}
		for _, trial := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/trial=%t", name, trial), func(b *testing.B) {
				b.ReportAllocs()
				b.ResetTimer()
				a := 0
				for i := 0; i < b.N; i++ {
					if trial {
						lr48trialBR(&a, payload, plain, tr, 0)
					} else {
						lr48stockBR(&a, payload, plain, tr, 0)
					}
				}
				b.ReportMetric(float64(a)/float64(b.N), "candidates/op")
			})
		}
	}
}
