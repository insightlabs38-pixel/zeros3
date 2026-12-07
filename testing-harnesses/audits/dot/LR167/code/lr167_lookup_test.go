package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"
)

type prediction167 struct {
	key    *[32]byte
	result *locRec
}

// This cache is confined to exactly one immutable packState and one request cohort.
// A slot is only a hint; compare all 256 bits before returning the prior answer.
// A cached nil is a definitive lookup result on this same snapshot only.
func predict167(st *packState, keys []*[32]byte, out []*locRec, mode int) (hits int) {
	if mode == 0 {
		st.bestManyPtrs281(keys, out)
		return 0
	}
	var table [32]prediction167
	var probes [locBatch]*[32]byte
	var positions [locBatch]int
	var got [locBatch]*locRec
	mask := uint32(15)
	if mode == 2 {
		mask = 31
	}
	for i := 0; i < len(keys); i += locBatch {
		if mode == 3 && i >= 32 && hits < 2 {
			st.bestManyPtrs281(keys[i:], out[i:])
			break
		}
		end := min(i+locBatch, len(keys))
		n := 0
		for j := i; j < end; j++ {
			k := keys[j]
			v := table[binary.LittleEndian.Uint32(k[:4])&mask]
			if v.key != nil && *v.key == *k {
				out[j] = v.result
				hits++
				continue
			}
			probes[n], positions[n] = k, j
			n++
		}
		if n > 0 {
			st.bestManyPtrs281(probes[:n], got[:n])
		}
		for k := 0; k < n; k++ {
			sum := probes[k]
			out[positions[k]] = got[k]
			table[binary.LittleEndian.Uint32(sum[:4])&mask] = prediction167{sum, got[k]}
		}
	}
	return hits
}

func TestLR167ExactPredictionTradeoff(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	confirm := os.Getenv("LR167_CONFIRM") != ""
	family := "primary"
	if confirm {
		family = "second corpus"
	}
	const corpus = 8192
	recs := make([]segRecord, corpus)
	miss := make([][32]byte, corpus)
	for i := range recs {
		b := fmt.Appendf(nil, "lr167 stored record %s %d", family, i)
		recs[i] = segRecord{sum: sha256.Sum256(b), data: b}
		miss[i] = sha256.Sum256(fmt.Appendf(nil, "lr167 missing record %s %d", family, i))
	}
	if confirm {
		for a := 0; a < len(recs); a += 2048 {
			if e = s.segs.commit(recs[a : a+2048]); e != nil {
				t.Fatal(e)
			}
			if a+2048 < len(recs) {
				size, e := s.segs.rotate(func(uint64, []packEntry, int64) bool { return true })
				if e != nil || size <= 0 {
					t.Fatal("rotate", size, e)
				}
			}
		}
	} else if e = s.segs.commit(recs); e != nil {
		t.Fatal(e)
	}
	st := s.packSnap()
	for _, n := range []int{8, 32, 64, 128, 254, 1024} {
		for lane := 0; lane < 7; lane++ {
			in := make([]*[32]byte, n)
			for i := range in {
				m := (i*4051 + 291) % corpus
				switch lane {
				case 0:
					in[i] = &recs[m].sum
				case 1:
					in[i] = &miss[m]
				case 2:
					in[i] = &recs[(i%8)*53].sum
				case 3:
					if i >= 32 && i%4 != 0 {
						in[i] = &recs[(i%8)*53].sum
					} else {
						in[i] = &miss[m]
					}
				case 4:
					if i%4 != 0 {
						in[i] = &recs[(i%8)*53].sum
					} else {
						in[i] = &miss[m]
					}
				case 5:
					in[i] = &miss[i%6]
				case 6:
					if (i/16)%2 == 0 {
						in[i] = &recs[(m%16)*53].sum
					} else {
						in[i] = &recs[m].sum
					}
				}
			}
			want, out := make([]*locRec, n), make([]*locRec, n)
			for i := range in {
				want[i] = st.best(in[i])
			}
			for mode := range 4 {
				h := predict167(st, in, out, mode)
				if !slices.Equal(out, want) {
					t.Fatalf("mismatch n=%d lane=%d mode=%d", n, lane, mode)
				}
				if (lane == 0 || lane == 1) && h != 0 {
					t.Fatalf("unexpected repetition lane=%d mode=%d", lane, mode)
				}
			}
			count := max(350, 180000/n)
			if confirm {
				masked := st.withoutPacks([]int32{0})
				for i := range in {
					want[i] = masked.best(in[i])
				}
				for mode := range 4 {
					predict167(masked, in, out, mode)
					if !slices.Equal(out, want) {
						t.Fatalf("retirement mismatch %d/%d/%d", n, lane, mode)
					}
				}
				for i := range in {
					want[i] = st.best(in[i])
				}
			}
			for round := 0; round < 6; round++ {
				for q := 0; q < 5; q++ {
					mode := (q + round) % 5
					run := mode
					if run == 4 {
						run = 0
					}
					start := time.Now()
					total := 0
					for r := 0; r < count; r++ {
						total += predict167(st, in, out, run)
					}
					elapsed := time.Since(start)
					if !slices.Equal(out, want) {
						t.Fatal(n, lane, mode)
					}
					fmt.Printf("LR167 %d %d %d %d %d %d %d\n", n, lane, round, mode, count, total, elapsed.Nanoseconds())
				}
			}
		}
	}
}
