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

var ma4074Mode int

func TestMA4074FramePlanner(t *testing.T) {
	defer func() { ma4074Mode = 0 }()
	for _, name := range []string{"tensor-history", "mixed-record-history", "mixed-record-residual-only"} {
		t.Run(name, func(t *testing.T) {
			ma4074Mode = 0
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
			p.noDemote = name == "mixed-record-residual-only"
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
			rounds := 4
			if testRace {
				rounds = 1
			}
			for round := range rounds {
				for arm := range 4 {
					ma4074Mode = (round + arm) % 4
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
						t.Fatalf("plan changed for arm %d\nstock=%+v\ncurrent=%+v", ma4074Mode, stock, current)
					}
					t.Logf("MA4074 planner shape=%s round=%d arm=%d ns=%d alloc=%d calls=%d nodes=%d options=%d planned=%d", name, round, ma4074Mode, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, got.Nodes, got.Options, got.Planned.Bytes)
				}
			}
			t.Logf("MA4074 exact: %s", name)
		})
	}
}

func TestMA4074FrameWire(t *testing.T) {
	defer func() { ma4074Mode = 0 }()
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
				ma4074Mode = 0
				want := df25Encode(t, [][]byte{base}, target, allow)
				for m := 1; m <= 3; m++ {
					ma4074Mode = m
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
		t.Logf("MA4074 exact: %d-byte framed wire and output", width)
	}
}

func TestMA4074DemoteParity(t *testing.T) {
	defer func(){ma4074Mode=0}()
	r:=rand.New(rand.NewPCG(4074,3))
	var cases,changed int
	for _,profile:=range []string{"same-diagonal","sparse","dense"}{
		for range 128 {
			var ops []xdOp
			const frameAt = int64(700)
			at:=frameAt
			for ix:=range 1+r.IntN(80){
				n:=int64(1+r.IntN(192))
				base,off:=0,at+32
				switch {
				case ix%7==0: base=-1
				case ix%4==0&&profile=="dense": base,off,n=1,at+16,63
				case ix%17==0&&profile=="sparse": base,off,n=1,at+16,63
				case ix%9==0: n=64
				}
				ops=append(ops,xdOp{tpos:at,n:n,base:base,off:off})
				at+=n
			}
			target:=make([]byte,int(at-frameAt))
			for i:=range target{target[i]=byte(r.Uint32())}
			for i:=range ops{
				op:=&ops[i]
				if op.base<0{op.lit=target[op.tpos-frameAt:op.tpos+op.n-frameAt]}
			}
			ma4074Mode=0
			want:=xdDemote(ops,target,frameAt)
			if want!=nil{changed++}
			for m:=1;m<=3;m++{
				ma4074Mode=m
				got:=xdDemote(ops,target,frameAt)
				if !reflect.DeepEqual(want,got){t.Fatalf("changed normalized ops profile=%s arm=%d",profile,m)}
				if m>=2&&got!=nil&&cap(got)!=len(got){t.Fatalf("allocation count changed: %d/%d",cap(got),len(got))}
			}
			cases++
		}
	}
	if changed==0||changed==cases{t.Fatalf("need both positive and no-op controls: %d/%d",changed,cases)}
	t.Logf("MA4074 exact: %d demotion programs (%d positive)",cases,changed)
}
