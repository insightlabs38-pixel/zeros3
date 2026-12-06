package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"testing"
)

func BenchmarkMA114Fallback(b *testing.B) {
	for _, file := range cases114(b) {
		d, f, h, bs := source114(b, file)
		for _, shape := range []string{"late", "reverse", "shuffled"} {
			data := append([]byte(nil), d...)
			body := append([]repCLBodyInfo(nil), bs...)
			tab := repCLTMethodDef
			n := f.Rows(tab)
			p := make([]uint32, n)
			for i := range n {
				p[i] = i + 1
			}
			switch shape {
			case "late":
				body[len(body)-2], body[len(body)-1] = body[len(body)-1], body[len(body)-2]
				// Preserve everything but the final inversion in the collector.
				p[n-1], p[n-2] = p[n-2], p[n-1]
			case "reverse":
				for i := range p {
					p[i] = n - uint32(i)
				}
				for i, j := 0, len(body)-1; i < j; i, j = i+1, j-1 {
					body[i], body[j] = body[j], body[i]
				}
			case "shuffled":
				r := rand.New(rand.NewSource(114))
				r.Shuffle(len(p), func(i, j int) { p[i], p[j] = p[j], p[i] })
				r.Shuffle(len(body), func(i, j int) { body[i], body[j] = body[j], body[i] })
			}
			for i, j := range p {
				if e := f.PutCol(data, tab, uint32(i+1), 0, f.Col(d, tab, j, 0)); e != nil {
					b.Fatal(e)
				}
			}
			for _, tc := range []struct {
				name     string
				collect  func(*repCLFile, *repCLclrSource, bool) ([]repCLBodyInfo, error)
				validate func(*repCLFile, *repCLHeapView, []repCLBodyInfo, func(*repCLBodyInfo) uint32)
			}{
				{"reference", collect114Reference, body114Reference}, {"preferred", repCLcompactFindBodiesAt, repCLvalidatePhysicalBodies},
			} {
				for _, lane := range []string{"collect", "validate"} {
					b.Run(fmt.Sprintf("%s/%s/%s/%s", name114(file), shape, lane, tc.name), func(b *testing.B) {
						r := bytes.NewReader(data)
						q := make([]repCLBodyInfo, len(body))
						tok := func(x *repCLBodyInfo) uint32 { return x.Body.LocalTok }
						b.ReportAllocs()
						for b.Loop() {
							if lane == "collect" {
								source := &repCLclrSource{r: r, size: int64(len(data)), lo: -1}
								x, e := tc.collect(f, source, false)
								if e != nil {
									b.Fatal(e)
								}
								sink114b = x
							} else {
								copy(q, body)
								tc.validate(f, h, q, tok)
								sink114b = q
							}
						}
					})
				}
			}
		}
	}
}
