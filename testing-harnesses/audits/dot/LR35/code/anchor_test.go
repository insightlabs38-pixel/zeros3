package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func lr35Bytes(t testing.TB, kind string, n int, seed int64) []byte {
	t.Helper()
	if kind == "lua" || kind == "nginx" {
		root := os.Getenv("LR35_FIXTURES")
		if root == "" {
			t.Skip("LR35_FIXTURES missing")
		}
		d, e := os.ReadFile(filepath.Join(root, kind+".tar"))
		if e != nil {
			t.Fatal(e)
		}
		p := int(seed) % 32263
		return d[p : p+min(n, len(d)-p)]
	}
	d := make([]byte, n)
	switch kind {
	case "random":
		rand.New(rand.NewSource(seed)).Read(d)
	case "repeated":
		for i := range d {
			d[i] = byte(i % 71)
		}
	default:
		r := rand.New(rand.NewSource(seed))
		for i := range d {
			if i%199 > 158 {
				d[i] = byte(r.Intn(256))
			} else {
				d[i] = byte(i % 128)
			}
		}
	}
	return d
}
func lr35Words(x *dwDcoreIndex) []uint64 { return x.table }

func lr35Oracle(x *dwDcoreIndex) (table []uint64, accepted, dropped int) {
	table = make([]uint64, len(lr35Words(x)))
	p := x.p
	for b, data := range x.bases {
		for j := 0; j+p.Window <= len(data); j++ {
			value := dwDcore_rollInit(data[j : j+p.Window])
			if x.nbits > 0 && value*dwDcore_sampleK>>(64-x.nbits) != 0 {
				continue
			}
			m := dwDcore_mix64(value)
			k := int(m >> x.tshift)
			tag := m >> 8 & 0xffffff
			kept := false
			duplicates := 0
			for probe := 0; probe < p.MaxProbe; probe++ {
				pos := (k + probe) % len(table)
				old := table[pos]
				if old == 0 {
					table[pos] = tag<<dwDcore_posBits | uint64(x.starts[b]+int64(j)+1)
					kept = true
					break
				}
				if old>>dwDcore_posBits == tag {
					duplicates++
					if duplicates == p.Slots {
						break
					}
				}
			}
			if kept {
				accepted++
			} else {
				dropped++
			}
		}
	}
	return
}
func lr35Target(b [][]byte) []byte {
	var v []byte
	for j, src := range b {
		if len(src) == 0 {
			continue
		}
		start := min(j*1177, len(src)-1)
		n := min(41015, len(src)-start)
		v = append(v, src[start:start+n]...)
		v = append(v, "zeroS3 checkpoint, exact match"...)
	}
	return v
}
func TestLR35ExactAnchors(t *testing.T) {
	cases := 0
	receipt := sha256.New()
	for _, kind := range []string{"random", "repeated", "mixed", "lua", "nginx"} {
		for _, n := range []int{0, 17, 1631, 65321, 543291} {
			if n == 0 && (kind == "lua" || kind == "nginx") {
				continue
			}
			for _, shape := range []int{0, 1, 2} {
				sets := [][]byte{lr35Bytes(t, kind, n, 31)}
				p := dwDcoreDefaultParams()
				if shape == 1 {
					sets = append(sets, lr35Bytes(t, kind, n/3, 1700))
					p.Slots = 1
					p.MaxProbe = 2
				} else if shape == 2 {
					p.Window = 64
					p.MaxAnchors = 8192
					p.MinSampleBits = 3
					p.MaxProbe = 64
					p.Slots = 16
				}
				x, e := dwDcoreBuildIndex(sets, p)
				if e != nil {
					t.Fatal(e)
				}
				words, wantA, wantD := lr35Oracle(x)
				if !slices.Equal(words, lr35Words(x)) || x.Anchors != wantA || x.Dropped != wantD {
					t.Fatalf("exact words or counts differ kind=%s n=%d shape=%d A=%d/%d D=%d/%d", kind, n, shape, x.Anchors, wantA, x.Dropped, wantD)
				}
				target := lr35Target(sets)
				var table bytes.Buffer
				for _, word := range lr35Words(x) {
					var raw [8]byte
					binary.LittleEndian.PutUint64(raw[:], word)
					table.Write(raw[:])
				}
				tableSHA := sha256.Sum256(table.Bytes())
				for _, loc := range []int{0, 8, 32} {
					got := x.MatchLocal(target, loc)
					var out []byte
					for _, op := range got {
						if op.TPos != int64(len(out)) {
							t.Fatal("noncontiguous match program")
						}
						if op.Base < 0 {
							out = append(out, op.Lit...)
						} else {
							out = append(out, sets[op.Base][op.Off:op.Off+op.N]...)
						}
					}
					if !bytes.Equal(out, target) {
						t.Fatalf("replay differs in exact lane %s n=%d shape=%d loc=%d", kind, n, shape, loc)
					}
					bs, e := json.Marshal(got)
					if e != nil {
						t.Fatal(e)
					}
					fmt.Fprintf(receipt, "%s/%d/%d/%d/%d/%d/%x/%x\n", kind, n, shape, loc, wantA, wantD, tableSHA, sha256.Sum256(bs))
					cases++
				}
			}
		}
	}
	t.Logf("LR35ANCHOR cases=%d receipt=%x", cases, receipt.Sum(nil))
}

var lr35Sink *dwDcoreIndex

func BenchmarkLR35Build(b *testing.B) {
	for _, c := range []struct {
		n     int
		kind  string
		extra bool
	}{
		{1024, "random", false}, {4096, "mixed", false}, {8192, "random", false}, {65536, "random", false}, {65536, "repeated", false}, {65536, "nginx", false},
		{512 << 10, "random", false}, {512 << 10, "repeated", false}, {512 << 10, "lua", false}, {512 << 10, "nginx", true}, {4 << 20, "nginx", true}, {4 << 20, "random", false},
	} {
		b.Run(fmt.Sprintf("N%d/%s/Multi%t", c.n, c.kind, c.extra), func(b *testing.B) {
			input := [][]byte{lr35Bytes(b, c.kind, c.n, 67)}
			if c.extra {
				input = append(input, lr35Bytes(b, "lua", c.n/2, 8111))
			}
			p := dwDcoreDefaultParams()
			b.ReportAllocs()
			for b.Loop() {
				var e error
				lr35Sink, e = dwDcoreBuildIndex(input, p)
				if e != nil {
					b.Fatal(e)
				}
			}
		})
	}
}
