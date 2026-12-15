package main

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

var ma3842Short bool

func TestMA3842ConcatGate(t *testing.T) {
	defer func() { ma3842Short = false }()
	for _, n := range []int{32, 32768} {
		for _, mix := range []bool{false, true} {
			t.Run(fmt.Sprintf("%d-mix%t", n, mix), func(t *testing.T) {
				m := newRepMem()
				chunk := bytes.Repeat([]byte("cde12345"), 16)
				sha := m.put(chunk)
				empty := m.put(nil)
				child, _ := m.concatOf(chunk)
				root := &repObject{Kind: repKindConcat}
				var raw []byte
				var derivedAt int64 = -1
				for i := range n {
					if i%11 == 0 {
						root.Members = append(root.Members, repMember{Role: repStored, SHA: empty})
					}
					row := repMember{Role: repStored, SHA: sha, Size: int64(len(chunk))}
					if mix && i == n/2 {
						row.Role = repDerived
						row.Child = child
						derivedAt = int64(len(raw))
					}
					root.Members = append(root.Members, row)
					raw = append(raw, chunk...)
				}
				root.Size = int64(len(raw))
				id := m.putRep(root)
				env := &repEnv{Src: m, Limits: repProdLimits}
				call, e := env.open(id)
				mustOK(t, e)
				size := int64(len(raw))
				for _, z := range []struct {
					name string
					a, b int64
				}{{"early", 2, 391}, {"late", size - 305, size - 37}, {"whole", 0, size}, {"middle", size/2 - 1, size/2 + 22}, {"zero", size / 2, size / 2}} {
					ma3842Short = false
					expect := concatRangeSupported(call.Rep, z.a, z.b)
					if mix && z.name == "middle" && (expect || derivedAt < 0) {
						t.Fatal("legitimate overlap fell back incorrectly")
					}
					for _, candidate := range []bool{false, true} {
						ma3842Short = candidate
						if concatRangeSupported(call.Rep, z.a, z.b) != expect {
							t.Fatal("range eligibility changed")
						}
						if z.a == z.b || !expect {
							continue
						}
						read, e := repRangeReader(call, z.a, z.b-z.a)
						mustOK(t, e)
						if read == nil {
							t.Fatal("native range missing")
						}
						var w bytes.Buffer
						mustOK(t, read(&w))
						if !bytes.Equal(w.Bytes(), raw[z.a:z.b]) {
							t.Fatal("native exact bytes differ")
						}
					}
					rounds, reps := 5, 200
					if testRace {
						rounds, reps = 1, 20
					}
					for q := range rounds {
						for _, mode := range []int{q % 2, 1 - q%2} {
							ma3842Short = mode == 1
							found := 0
							start := time.Now()
							for range reps {
								if concatRangeSupported(call.Rep, z.a, z.b) {
									found++
								}
							}
							elapsed := time.Since(start).Nanoseconds()
							if expect && found != reps || !expect && found != 0 {
								t.Fatal("timed gate differs")
							}
							t.Logf("MA3842 price n=%d mixed=%t shape=%s r=%d arm=%d ns=%d reps=%d found=%d", n, mix, z.name, q, mode, elapsed, reps, found)
						}
					}
				}
				t.Logf("MA3842 exact: typed native Concat and preserved eligibility n=%d mixed=%t", n, mix)
			})
		}
	}
}
