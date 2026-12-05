package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"slices"
	"testing"
)

type ma82BlockCase struct {
	wire, plain, hist []byte
	seq               []hcLz4z3Seq
}

func ma82Nth(t testing.TB, f, body string, k int) ma82BlockCase {
	w, p := ma82Read(t, f), ma82Read(t, body)
	d, e := hcLz4z3_parseDescriptor(w)
	if e != nil {
		t.Fatal(e)
	}
	at, off := d.hl, 0
	for i := 0; i <= k; i++ {
		tag := binary.LittleEndian.Uint32(w[at:])
		at += 4
		n := int(tag & 0x7fffffff)
		payload := w[at : at+n]
		at += n
		if d.bcks {
			at += 4
		}
		if tag>>31 == 1 {
			off += n
			continue
		}
		var hist []byte
		if !d.indep {
			hist = p[max(0, off-hcLz4z3_maxOff):off]
		}
		plain, seq, e := hcLz4z3DecodeH(payload, hist, -1, hcLz4z3Limits{})
		if e != nil {
			t.Fatal(e)
		}
		if i == k {
			return ma82BlockCase{payload, plain, hist, seq}
		}
		off += len(plain)
	}
	t.Fatal("no compressed block")
	return ma82BlockCase{}
}
func ma82Period(t testing.TB) ma82BlockCase {
	hist := make([]byte, 65535)
	for i := range hist {
		hist[i] = byte(i*31 + i/7)
	}
	const period = 513
	seq := []hcLz4z3Seq{{Lit: 0, Match: (1 << 20) - 5, Off: period}, {Lit: 5}}
	p := make([]byte, 1<<20)
	for i := range p {
		p[i] = hist[len(hist)-period+i%period]
	}
	w, e := hcLz4z3BuildH(hist, p, seq)
	if e != nil {
		t.Fatal(e)
	}
	return ma82BlockCase{w, p, hist, seq}
}
func TestMA82PairedHistoryEdges(t *testing.T) {
	cases := 0
	for _, f := range []ma82BlockCase{ma82Period(t), ma82Nth(t, "checker.link.b4.frame.lz4", "checker.full", 10), ma82Nth(t, "checker.ind.b4.frame.lz4", "checker.full", 10)} {
		for _, want := range []int{-1, len(f.plain), len(f.plain) - 1, len(f.plain) + 1} {
			a, as, ae := hcLz4z3DecodeH(f.wire, f.hist, want, hcLz4z3Limits{})
			b, bs, be := ma82DecodeTrial(f.wire, f.hist, want, hcLz4z3Limits{})
			if !bytes.Equal(a, b) || !slices.Equal(as, bs) || fmt.Sprint(ae) != fmt.Sprint(be) {
				t.Fatalf("paired decode %d %v vs %v", want, ae, be)
			}
			cases++
		}
		a, e := ma82BuildTrial(f.hist, f.plain, f.seq)
		if e != nil || !bytes.Equal(a, f.wire) {
			t.Fatalf("rebuild %v", e)
		}
	}
	fmt.Printf("exact count/output-limit controls=%d\n", cases)
}
func BenchmarkMA82DirectBlocks(b *testing.B) {
	for _, x := range []struct {
		n string
		c ma82BlockCase
	}{{"period", ma82Period(b)}, {"linked", ma82Nth(b, "checker.link.b4.frame.lz4", "checker.full", 10)}, {"independent", ma82Nth(b, "checker.ind.b4.frame.lz4", "checker.full", 10)}} {
		f := x.c
		for _, trial := range []bool{false, true} {
			df, bf := hcLz4z3DecodeH, hcLz4z3BuildH
			if trial {
				df, bf = ma82DecodeTrial, ma82BuildTrial
			}
			b.Run(fmt.Sprintf("%s/decode=%t", x.n, trial), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, _, e := df(f.wire, f.hist, -1, hcLz4z3Limits{}); e != nil {
						b.Fatal(e)
					}
				}
			})
			b.Run(fmt.Sprintf("%s/build=%t", x.n, trial), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if _, e := bf(f.hist, f.plain, f.seq); e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
