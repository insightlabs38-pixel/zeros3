package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"math/rand/v2"
	"os"
	"reflect"
	"runtime"
	"sort"
	"testing"
	"time"
)

var ma4068Mode int

func TestMA4068FramePlanner(t *testing.T) {
	defer func() { ma4068Mode = 0 }()
	for _, name := range []string{"tensor-history", "mixed-record-history"} {
		t.Run(name, func(t *testing.T) {
			ma4068Mode = 0
			var l *authLab
			if name == "tensor-history" {
				l, _ = df110History(t)
			} else {
				l = newAuthLab(t)
				r := rand.New(rand.NewPCG(4054, 44))
				for _, key := range []string{"random", "near", "half"} {
					for range 3 {
						data := make([]byte, 896<<10)
						for i := range data {
							data[i] = byte(r.Uint32())
						}
						switch key {
						case "near":
							for i := len(data) * 15 / 16; i < len(data); i++ {
								data[i] = byte(i % 11)
							}
						case "half":
							for i := len(data) / 2; i < len(data); i++ {
								data[i] = byte(i % 23)
							}
						}
						l.put("price/"+key, data)
					}
				}
				l.reclaim()
			}
			p := df110ZN7Policy(false)
			p.Apply = false
			p.noPlanCache = true
			type proof struct {
				States  [4]OptimizeState
				Counts  [8]int
				ZN7     [5]int64
				Changes []OptimizeChange
			}
			exact := func(r OptimizeReport) proof {
				z := proof{
					States:  [4]OptimizeState{r.CDCOnly, r.Current, r.Local, r.Planned},
					Counts:  [8]int{r.Nodes, r.Live, r.Partitions, r.Options, r.Components, r.Encodes, r.Applied, r.Failed},
					Changes: r.Changes,
				}
				sort.Slice(z.Changes, func(i, j int) bool {
					a, b := z.Changes[i], z.Changes[j]
					if a.SHA != b.SHA {
						return a.SHA < b.SHA
					}
					return a.Key < b.Key
				})
				if r.ZN7 != nil {
					z.ZN7 = [5]int64{int64(r.ZN7.Options), int64(r.ZN7.CacheHits), int64(r.ZN7.Failed), r.ZN7.InBytes, r.ZN7.OutBytes}
				}
				return z
			}
			journalHash := func() [32]byte {
				raw, err := os.ReadFile(l.s.journal.f.Name())
				mustOK(t, err)
				return sha256.Sum256(raw)
			}
			var stock proof
			rounds := 5
			if testRace {
				rounds = 1
			}
			for round := range rounds {
				for arm := range 5 {
					ma4068Mode = (round + arm) % 5
					l.close()
					l.open()
					before := journalHash()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					now := time.Now()
					got, err := l.s.AuthorityOptimize(context.Background(), p)
					ns := time.Since(now).Nanoseconds()
					runtime.ReadMemStats(&b)
					mustOK(t, err)
					if got.Nodes < 3 || got.Applied != 0 || got.Failed != 0 || got.Written != 0 || before != journalHash() {
						t.Fatalf("not a stable dry run: %v %v %+v", before, journalHash(), got)
					}
					current := exact(got)
					if round == 0 && arm == 0 {
						stock = current
						if name == "tensor-history" && stock.ZN7[0] == 0 {
							t.Fatal("tensor fixture offered no ZN7 option")
						}
					} else if !reflect.DeepEqual(stock, current) {
						t.Fatalf("plan changed for arm %d\nstock=%+v\ncurrent=%+v", ma4068Mode, stock, current)
					}
					t.Logf("MA4068 planner shape=%s round=%d arm=%d ns=%d alloc=%d calls=%d nodes=%d options=%d planned=%d", name, round, ma4068Mode, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, got.Nodes, got.Options, got.Planned.Bytes)
				}
			}
			t.Logf("MA4068 exact: %s", name)
		})
	}
}

func TestMA4068FrameWire(t *testing.T) {
	defer func() { ma4068Mode = 0 }()
	for _, width := range []int{300 << 10, 2 << 20} {
		for _, relocated := range []bool{false, true} {
			base, target := df25Reloc(uint64(width), width)
			if !relocated {
				base = bytes.Repeat([]byte("a text record with numbered values 0 and 66341\n"), width/43+2)[:width]
				target = bytes.Clone(base)
				for k := 161; k < len(target); k += 4915 {
					target[k] = '#'
				}
			}
			for _, allow := range []bool{false, true} {
				ma4068Mode = 0
				want := df25Encode(t, [][]byte{base}, target, allow)
				for m := 1; m <= 4; m++ {
					ma4068Mode = m
					got := df25Encode(t, [][]byte{base}, target, allow)
					if !bytes.Equal(got, want) {
						t.Fatalf("exact framed bytes changed: arm=%d width=%d relocated=%v residual=%v", m, width, relocated, allow)
					}
					decoded, e := df16EngineDecode(got, [][]byte{base})
					mustOK(t, e)
					if !bytes.Equal(decoded, target) {
						t.Fatal("decoded framed bytes changed")
					}
				}
			}
		}
		t.Logf("MA4068 exact: %d-byte framed wire and output", width)
	}
}
