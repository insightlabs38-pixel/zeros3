package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"time"
)

type record struct {
	id   int
	data int64
	meta bool
	zone int
}
type context struct {
	records     []record
	target, min int64
	seed        int
	mode        string
}
type batch struct {
	rows              []record
	physical, charged int64
}

const header = 44 // native packRecordHeaderSize at the checked DF45 pin.
var fractions = []int64{0, 100_000_000, 120_000_000, 123_000_000, 120_456_000, 123_456_789, 800, 800_000, 901_234_560}

func stamp(r record, seed, epoch int) time.Time {
	n := fractions[(r.id+seed*17+epoch*(3+r.id%7))%len(fractions)]
	z := time.FixedZone("fixed", r.zone)
	return time.Unix(1807210000+int64(r.id%100), n).In(z)
}
func prices(r record, seed, epoch int, mode string) (size, charged int64) {
	if !r.meta {
		return r.data + header, r.data + header
	}
	t := stamp(r, seed, epoch)
	text, e := t.MarshalText()
	if e != nil {
		panic(e)
	}
	// r.data omits only timestamp bytes; surrounding JSON/binary framing
	// is fixed for the compared time envelope (short length-prefix regime).
	size = r.data + int64(len(text)) + header
	charged = size
	switch mode {
	case "actual":
	case "upper":
		_, off := t.Zone()
		exactUpper := int64(30)
		if off != 0 {
			exactUpper += 5
		}
		if int64(len(text)) > exactUpper {
			panic("bad timestamp envelope")
		}
		charged = r.data + exactUpper + header
	case "rounded":
		charged = (size + 1023) / 1024 * 1024
	case "data-only":
		charged = 0
	default:
		panic(mode)
	}
	return
}
func cuts(ctx context, epoch int) []batch {
	var out []batch
	var charge, phys int64
	start := 0
	for i, r := range ctx.records {
		a, b := prices(r, ctx.seed, epoch, ctx.mode)
		charge += b
		phys += a
		if charge >= ctx.target {
			out = append(out, batch{ctx.records[start : i+1], phys, charge})
			start = i + 1
			phys, charge = 0, 0
		}
	}
	if start < len(ctx.records) {
		left := batch{ctx.records[start:], phys, charge}
		if charge >= ctx.min || len(out) == 0 {
			out = append(out, left)
		} else {
			b := &out[len(out)-1]
			b.rows = ctx.records[start-len(b.rows):]
			b.physical += phys
			b.charged += charge
		}
	}
	return out
}
func boundaries(out []batch, n int) (map[int][32]byte, int64, int64, int64) {
	m := make(map[int][32]byte, n)
	var total, unused, peak int64
	for _, b := range out {
		total += b.physical
		unused += b.charged - b.physical
		peak = max(peak, b.physical)
		h := sha256.New()
		var buf [8]byte
		for _, r := range b.rows {
			binary.LittleEndian.PutUint64(buf[:], uint64(r.id))
			h.Write(buf[:])
		}
		d := [32]byte(h.Sum(nil))
		for _, r := range b.rows {
			if _, exists := m[r.id]; exists {
				panic("duplicate record")
			}
			m[r.id] = d
		}
	}
	if len(m) != n {
		panic("lost records")
	}
	return m, total, unused, peak
}
func makeRows(n, seed int, shape string) []record {
	rg := rand.New(rand.NewSource(int64(72831 + seed)))
	out := make([]record, n)
	for i := range out {
		p := record{id: i, data: 64 << 10}
		switch shape {
		case "bulk":
			p.meta = i%19 == 0
			p.data += int64(rg.Intn(192 << 10))
		case "mixed":
			p.meta = i%4 == 0
			p.data = 8192 + int64(rg.Intn(32768))
		case "metadata":
			p.meta = i%2 == 0
			p.data = 1024 + int64(rg.Intn(7168))
		case "knife":
			p.meta = i%3 == 0
			p.data = 4096 + int64((i%7)*472)
		default:
			panic(shape)
		}
		if p.meta {
			p.data = 400 + int64(rg.Intn(3800))
			if i%12 == 0 {
				p.zone = 5*3600 + 30*60
			}
		}
		out[i] = p
	}
	return out
}
func main() {
	// Compare the precise encoder envelope for legacy JSON and a short
	// binary string: time.MarshalText carries one short varint length.
	for _, tz := range []int{0, 60, 19800, -480 * 60} {
		for _, n := range fractions {
			t := time.Unix(1807210000, n).In(time.FixedZone("fixed", tz))
			js, e := json.Marshal(t)
			if e != nil {
				panic(e)
			}
			tx, e := t.MarshalText()
			if e != nil {
				panic(e)
			}
			if len(js) != len(tx)+2 || len(tx) >= 128 {
				panic("unexpected wire separator")
			}
		}
	}
	fmt.Println("UTC/non-UTC JSON and binary-length-envelope parity PASS")
	for _, shape := range []string{"bulk", "mixed", "metadata", "knife"} {
		for _, nominalTarget := range []int64{1 << 20, 8 << 20, 64 << 20} {
			for seed := range 10 {
				target := nominalTarget
				rows := makeRows(5000, seed, shape)
				if shape == "knife" {
					// Force a true incumbent boundary on this experiment only. An
					// arbitrary target is still covered by all other workload shapes.
					var sz int64
					k := 0
					for i, r := range rows {
						a, _ := prices(r, seed, 0, "actual")
						sz += a
						if sz >= target {
							k = i + 1
							break
						}
					}
					if k > 0 {
						target = sz
					}
				}
				for _, mode := range []string{"actual", "upper", "rounded", "data-only"} {
					ctx := context{records: rows, target: target, min: target / 4, seed: seed, mode: mode}
					initial := cuts(ctx, 0)
					original, _, _, _ := boundaries(initial, len(rows))
					for epoch := range 16 {
						bs := cuts(ctx, epoch)
						got, total, slack, peak := boundaries(bs, len(rows))
						n := 0
						for _, r := range rows {
							if got[r.id] != original[r.id] {
								n++
							}
						}
						if mode == "upper" && n != 0 {
							panic("upper-bound rule changed a membership")
						}
						fmt.Printf("LR145 shape=%s target=%d run=%d epoch=%d mode=%s packs=%d moved=%d bytes=%d paddingCharge=%d peak=%d\n", shape, target, seed, epoch, mode, len(bs), n, total, slack, peak)
					}
				}
			}
		}
	}
	// Negative control: normalizing price cannot stabilize an input reordering.
	rows := makeRows(5000, 0, "mixed")
	c := context{records: rows, target: 1 << 20, min: 256 << 10, seed: 0, mode: "upper"}
	old, _, _, _ := boundaries(cuts(c, 0), len(rows))
	slices.Reverse(rows)
	now, _, _, _ := boundaries(cuts(c, 1), len(rows))
	n := 0
	for k, v := range now {
		if v != old[k] {
			n++
		}
	}
	fmt.Printf("LR145 reorder-control moved=%d\n", n)
}
