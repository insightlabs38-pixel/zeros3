// f37sim runs the F37 model experiments over exported store inventories.
//
//	f37sim static -inv DIR [-offload F] [-budgets ...]      overhead, padding, coverage per arm
//	f37sim fail   -inv DIR -seed S -trials N [-classes ...]  failure classes per arm
//	f37sim mc     -inv DIR -seed S -years N -risk mid         modelled annual loss per arm
//	f37sim life   -inv DIR                                    lifecycle IO per policy
//	f37sim phys   -inv DIR -src STORE -work STORE -arm A -budget B -lose N
//	              encodes parity from the real packs of STORE, deletes N packs
//	              from the disposable copy WORK, rebuilds them from parity and
//	              compares every rebuilt pack with the original byte for byte
//
// Output is JSON lines on stdout. Every row names its inputs.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"f37/protect"
)

var (
	invDir  = flag.String("inv", "", "inventory directory (NN.json.gz per step)")
	step    = flag.Int("step", -1, "step to analyse (-1: last)")
	offload = flag.Float64("offload", 0, "fraction of pack bytes, oldest first, whose body lives in the bucket domain")
	budgets = flag.String("budgets", "0.125,0.25,0.5,1", "redundancy budgets (fraction of pack bytes)")
	arms    = flag.String("arms", strings.Join(protect.Arms, ","), "arms")
	seed    = flag.Uint64("seed", 1, "seed")
	trials  = flag.Int("trials", 200, "trials per class")
	classes = flag.String("classes", "single,multi2,multi3,multi5,sector64,meta,cohort,parity+1,local,bucket", "failure classes")
	years   = flag.Int("years", 2000, "simulated years")
	risk    = flag.String("risk", "mid", "risk parameter set")
	label   = flag.String("label", "", "free label copied to every row")
	srcDir  = flag.String("src", "", "phys: original store directory (read only)")
	workDir = flag.String("work", "", "phys: disposable copy of the store to damage and rebuild")
	physArm = flag.String("arm", "stream-rs2", "phys: arm")
	physB   = flag.Float64("budget", 0.25, "phys: budget")
	lose    = flag.Int("lose", 1, "phys: packs to delete")
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: f37sim static|fail|mc|life [flags]")
		os.Exit(2)
	}
	cmd := os.Args[1]
	flag.CommandLine.Parse(os.Args[2:])
	enc := json.NewEncoder(os.Stdout)
	switch cmd {
	case "static":
		m := model()
		for _, a := range strings.Split(*arms, ",") {
			for _, b := range parseBudgets() {
				t0 := time.Now()
				l := protect.Build(m, protect.SchemeSpec{Arm: a, Budget: b})
				enc.Encode(map[string]any{"exp": "static", "label": *label, "store": m.Inv.Name, "step": m.Inv.Step, "offload": *offload,
					"arm": a, "budget": b, "layout": l.Name, "pack_bytes": m.TotalBytes(), "parity_bytes": l.ParityBytes(),
					"overhead": float64(l.ParityBytes()) / float64(m.TotalBytes()), "pad_bytes": l.PadBytes(),
					"protected_frac": float64(l.ProtectedBytes()) / float64(m.TotalBytes()), "stripes": len(l.Stripes),
					"code": codeName(l), "plan_ms": time.Since(t0).Seconds() * 1000})
				if a == "none" || a == "intra-xor8" || a == "domain-xor" {
					break
				}
			}
		}
	case "fail":
		m := model()
		for _, a := range strings.Split(*arms, ",") {
			for _, b := range parseBudgets() {
				l := protect.Build(m, protect.SchemeSpec{Arm: a, Budget: b})
				for _, cl := range strings.Split(*classes, ",") {
					r := rand.New(rand.NewPCG(*seed, hash(cl)))
					agg := map[string]float64{}
					n := *trials
					if cl == "single" || cl == "meta" {
						n = len(m.Units)
					}
					if cl == "local" || cl == "bucket" {
						n = 1
					}
					anyLoss := 0
					for t := 0; t < n; t++ {
						ls := gen(m, l, cl, t, r)
						o := protect.Evaluate(l, ls)
						im := m.Impact(o.Unrecovered)
						if im.LostRoots > 0 {
							anyLoss++
						}
						agg["lost_roots"] += float64(im.LostRoots)
						agg["lost_current"] += float64(im.LostCurrent)
						agg["lost_logical"] += float64(im.LostLogical)
						agg["lost_cur_logical"] += float64(im.LostCurLog)
						agg["lost_chunks"] += float64(im.LostChunks)
						agg["damaged_bytes"] += float64(o.LostBytes)
						agg["recovered_bytes"] += float64(o.Recovered)
						agg["repair_read_bytes"] += float64(o.ReadBytes)
					}
					row := map[string]any{"exp": "fail", "label": *label, "store": m.Inv.Name, "step": m.Inv.Step, "offload": *offload, "seed": *seed,
						"arm": a, "budget": b, "layout": l.Name, "overhead": float64(l.ParityBytes()) / float64(m.TotalBytes()),
						"class": cl, "trials": n, "p_any_root_lost": float64(anyLoss) / float64(n)}
					for k, v := range agg {
						row[k] = v / float64(n)
					}
					enc.Encode(row)
				}
				if a == "none" || a == "intra-xor8" || a == "domain-xor" {
					break
				}
			}
		}
	case "mc":
		m := model()
		var rp protect.RiskParams
		for _, x := range protect.RiskSets {
			if x.Name == *risk {
				rp = x
			}
		}
		windows := int(365 / rp.WindowDays)
		for _, a := range strings.Split(*arms, ",") {
			for _, b := range parseBudgets() {
				l := protect.Build(m, protect.SchemeSpec{Arm: a, Budget: b})
				r := rand.New(rand.NewPCG(*seed, hash(a)))
				var lossYears, curYears int
				var lostLog, lostCur float64
				for y := 0; y < *years; y++ {
					yl, yc := false, false
					for w := 0; w < windows; w++ {
						ls := protect.WindowSample(m, l, rp, r)
						if ls.Empty() {
							continue
						}
						im := m.Impact(protect.Evaluate(l, ls).Unrecovered)
						if im.LostRoots > 0 {
							yl = true
							lostLog += float64(im.LostLogical)
						}
						if im.LostCurrent > 0 {
							yc = true
							lostCur += float64(im.LostCurLog)
						}
					}
					if yl {
						lossYears++
					}
					if yc {
						curYears++
					}
				}
				enc.Encode(map[string]any{"exp": "mc", "label": *label, "store": m.Inv.Name, "step": m.Inv.Step, "offload": *offload, "seed": *seed,
					"risk": rp.Name, "arm": a, "budget": b, "layout": l.Name, "overhead": float64(l.ParityBytes()) / float64(m.TotalBytes()),
					"years": *years, "p_year_any_root": float64(lossYears) / float64(*years), "p_year_current": float64(curYears) / float64(*years),
					"lost_logical_per_year": lostLog / float64(*years), "lost_cur_logical_per_year": lostCur / float64(*years)})
				if a == "none" || a == "intra-xor8" || a == "domain-xor" {
					break
				}
			}
		}
	case "phys":
		runPhys(enc)
	case "life":
		invs := allInv()
		pols := []protect.LifePolicy{
			{Name: "rep-pack", Keyed: "pack", Kind: "rep"},
			{Name: "rep-chunk", Keyed: "chunk", Kind: "rep"},
			{Name: "rs2x8-pack-eager", Keyed: "pack", Kind: "eager", M: 2, K: 8},
			{Name: "rs2x8-pack-lazy", Keyed: "pack", Kind: "lazy", M: 2, K: 8},
			{Name: "rs2x8-chunk-eager", Keyed: "chunk", Kind: "eager", M: 2, K: 8},
			{Name: "rs2x8-chunk-lazy", Keyed: "chunk", Kind: "lazy", M: 2, K: 8},
			{Name: "tiered3-pack", Keyed: "pack", Kind: "tiered", M: 2, K: 8, Age: 3},
			{Name: "tiered3-chunk", Keyed: "chunk", Kind: "tiered", M: 2, K: 8, Age: 3},
			{Name: "tiered10-chunk", Keyed: "chunk", Kind: "tiered", M: 2, K: 8, Age: 10},
		}
		for _, p := range pols {
			r := protect.Lifecycle(invs, p)
			enc.Encode(map[string]any{"exp": "life", "label": *label, "store": invs[0].Name, "steps": len(invs), "policy": r.Policy, "keyed": r.Keyed,
				"read_bytes": r.ReadBytes, "write_bytes": r.WriteBytes, "born_bytes": r.BornBytes, "final_bytes": r.FinalBytes,
				"final_redundancy_bytes": r.FinalRedund, "pinned_dead_bytes": r.PinnedDead,
				"io_per_final_byte": float64(r.ReadBytes+r.WriteBytes) / float64(max(r.FinalBytes, 1)),
				"redundancy_frac":   float64(r.FinalRedund) / float64(max(r.FinalBytes, 1))})
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command", cmd)
		os.Exit(2)
	}
}

func codeName(l *protect.Layout) string {
	seen := map[string]bool{}
	var out []string
	for _, s := range l.Stripes {
		if !seen[s.Code.Name] {
			seen[s.Code.Name] = true
			out = append(out, s.Code.Name)
		}
	}
	return strings.Join(out, "+")
}

func hash(s string) uint64 {
	var h uint64 = 1469598103934665603
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h
}

func parseBudgets() []float64 {
	var out []float64
	for _, s := range strings.Split(*budgets, ",") {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			panic(err)
		}
		out = append(out, v)
	}
	return out
}

func invFiles() []string {
	fs, _ := filepath.Glob(filepath.Join(*invDir, "*.json.gz"))
	sort.Strings(fs)
	if len(fs) == 0 {
		fmt.Fprintln(os.Stderr, "no inventories in", *invDir)
		os.Exit(1)
	}
	return fs
}

func allInv() []*protect.Inventory {
	var out []*protect.Inventory
	for _, f := range invFiles() {
		inv, err := protect.LoadInventory(f)
		if err != nil {
			panic(err)
		}
		out = append(out, inv)
	}
	return out
}

func model() *protect.Model {
	fs := invFiles()
	f := fs[len(fs)-1]
	if *step >= 0 {
		f = fs[*step]
	}
	inv, err := protect.LoadInventory(f)
	if err != nil {
		panic(err)
	}
	// offload: oldest packs, by mtime, until the fraction of bytes is reached
	idx := make([]int, len(inv.Packs))
	var total int64
	for i := range idx {
		idx[i] = i
		total += inv.Packs[i].Size
	}
	sort.SliceStable(idx, func(a, b int) bool { return inv.Packs[idx[a]].MTime < inv.Packs[idx[b]].MTime })
	remote := map[int]bool{}
	var acc int64
	for _, i := range idx {
		if float64(acc+inv.Packs[i].Size) > *offload*float64(total) {
			break
		}
		acc += inv.Packs[i].Size
		remote[i] = true
	}
	return protect.NewModel(inv, func(p protect.Pack, i int) int {
		if remote[i] {
			return protect.DomBucket
		}
		return protect.DomLocal
	})
}

func gen(m *protect.Model, l *protect.Layout, cl string, t int, r *rand.Rand) *protect.Loss {
	switch {
	case cl == "single":
		return protect.PackLoss(m, t)
	case strings.HasPrefix(cl, "multi"):
		n, _ := strconv.Atoi(strings.TrimPrefix(cl, "multi"))
		return protect.RandomPacks(m, n, r)
	case strings.HasPrefix(cl, "sector"):
		n, _ := strconv.Atoi(strings.TrimPrefix(cl, "sector"))
		return protect.Sectors(m, n, 4096, r)
	case cl == "meta":
		return protect.MetaLoss(m, t)
	case cl == "cohort":
		return protect.Cohort(m, r)
	case strings.HasPrefix(cl, "parity+"):
		n, _ := strconv.Atoi(strings.TrimPrefix(cl, "parity+"))
		ls := protect.RandomPacks(m, n, r)
		protect.AddParityLoss(ls, l, 1, r)
		return ls
	case cl == "local":
		return protect.DomainLoss(protect.DomLocal)
	case cl == "bucket":
		return protect.DomainLoss(protect.DomBucket)
	}
	panic("unknown class " + cl)
}
