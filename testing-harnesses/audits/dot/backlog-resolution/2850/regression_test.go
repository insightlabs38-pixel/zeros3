package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"testing"
)

type repackChoice2846 struct {
	pick       []packUsage
	cost, gain int64
}

func choice2846(us []packUsage, budget int64, ratio bool) repackChoice2846 {
	order := slices.Clone(us)
	slices.SortStableFunc(order, func(a, b packUsage) int {
		if a.LiveLogicalBytes == 0 && b.LiveLogicalBytes != 0 {
			return -1
		}
		if b.LiveLogicalBytes == 0 && a.LiveLogicalBytes != 0 {
			return 1
		}
		if ratio && a.LiveLogicalBytes > 0 && b.LiveLogicalBytes > 0 {
			x, y := float64(a.benefit())/float64(a.LiveLogicalBytes), float64(b.benefit())/float64(b.LiveLogicalBytes)
			if x > y {
				return -1
			}
			if x < y {
				return 1
			}
		}
		if a.benefit() > b.benefit() {
			return -1
		}
		if a.benefit() < b.benefit() {
			return 1
		}
		return 0
	})
	var c repackChoice2846
	for _, u := range order {
		if u.LiveLogicalBytes <= budget-c.cost {
			c.pick = append(c.pick, u)
			c.cost += u.LiveLogicalBytes
			c.gain += u.benefit()
		}
	}
	return c
}
func optimal2846(us []packUsage, budget int64) repackChoice2846 {
	var c repackChoice2846
	for mask := uint64(0); mask < 1<<uint(len(us)); mask++ {
		var cost, gain int64
		for i, u := range us {
			if mask>>uint(i)&1 != 0 {
				cost += u.LiveLogicalBytes
				gain += u.benefit()
			}
		}
		if cost <= budget && (gain > c.gain || gain == c.gain && cost < c.cost) {
			c = repackChoice2846{cost: cost, gain: gain}
			for i, u := range us {
				if mask>>uint(i)&1 != 0 {
					c.pick = append(c.pick, u)
				}
			}
		}
	}
	return c
}
func TestBacklogNativeLogicalCarryBudget2850(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var buf bytes.Buffer
	z := gzip.NewWriter(&buf)
	_, e = z.Write(raw)
	must(e)
	must(z.Close())
	src := buf.Bytes()
	t.Setenv("ZEROS3_PUBLICATION", "txn")
	home := t.TempDir()
	s, e := OpenStore(home)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	remain := map[string][]byte{}
	pos := 0
	// Actual compressed source chunks from disjoint input, transferred through the normal object path.
	for group, n := range []int{33, 128, 56, 192, 72, 96, 144, 40, 160, 81, 64, 115} {
		for i := 0; i < n; i++ {
			key := fmt.Sprintf("g%02d/%04d", group, i)
			b := src[pos : pos+1024]
			pos += 1024
			_, e := s.PutObject("fixture", key, b, "", nil)
			must(e)
			remain[key] = b
		}
		s.sealSegments()
		// Half, sparse, or completely dead cohorts. Vary live fraction independent of size.
		del := n * ([]int{0, 10, 30, 75, 100, 60, 15, 90, 50, 5, 95, 40}[group]) / 100
		for i := 0; i < del; i++ {
			key := fmt.Sprintf("g%02d/%04d", group, i)
			must(s.DeleteObject("fixture", key))
			delete(remain, key)
		}
	}
	keep := 0
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&pr))
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(home)
	must(e)
	rr, e := s.reachabilityScan(false, nil)
	must(e)
	if !rr.OK() {
		t.Fatal(rr.Issues)
	}
	live := rr.liveSet()
	us := s.packUsagesLive(live)
	sel := selectRepackPacks(us, 100, false)
	if len(sel) < 8 || len(sel) > 20 {
		t.Fatal("expected actual heterogeneous native packs", len(sel))
	}
	for _, u := range sel {
		t.Logf("native eligible pack=%s logical carry=%d estimated reclaim=%d physical=%d live=%d dead=%d", u.ID, u.LiveLogicalBytes, u.benefit(), u.Size, u.LiveRecords, u.DeadRecords)
	}
	for _, budget := range []int64{32 << 10, 64 << 10, 128 << 10, 256 << 10, 512 << 10} {
		a, b, o := choice2846(sel, budget, false), choice2846(sel, budget, true), optimal2846(sel, budget)
		rows, cost := budgetRepackPacks(sel, budget, 0)
		var gain, actualCost int64
		for _, u := range rows {
			gain += u.benefit()
			actualCost += u.LiveLogicalBytes
		}
		if actualCost != cost || cost > budget || gain < max(a.gain, b.gain) || gain > o.gain {
			t.Fatal("native budget selection", budget, gain, cost, a, b, o)
		}
		t.Logf("native selection budget=%d gain=%d cost=%d optimum=%d", budget, gain, cost, o.gain)
		limited, lc := budgetRepackPacks(sel, budget, 2)
		if len(limited) > 2 || lc > budget {
			t.Fatal("combined constraints")
		}
	}
	// A count bound by itself still uses the original logic, and a roomy
	// carry constraint never reorders or changes the native eligible list.
	rows, _ := budgetRepackPacks(sel, 1<<40, 0)
	if len(rows) != len(sel) {
		t.Fatal("roomy budget removed candidate")
	}
	for i := range rows {
		if rows[i].ID != sel[i].ID {
			t.Fatal("roomy budget changed order")
		}
	}
	must(s.Close())
	cli := func(args ...string) RepackResult {
		t.Helper()
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogCarryBudgetCLI2850$", "--", "-store", home, "-max-live-percent", "100", "-compression", "off", "-max-carry-bytes", "131072", "-json"}, args...)...)
		cmd.Env = append(os.Environ(), "ZERO_CARRY_BUDGET_2850=1")
		out, e := cmd.Output()
		if e != nil {
			t.Fatalf("CLI %v: %s", e, out)
		}
		var r RepackResult
		must(json.Unmarshal(out, &r))
		return r
	}
	dry := cli()
	if !dry.DryRun || !dry.LiveSetOK || dry.CarryBudgetBytes != 131072 || dry.SelectedCarryBytes > 131072 || dry.PacksDeferred == 0 || dry.PacksSelected == 0 {
		t.Fatal("native CLI dry", dry)
	}
	actual := cli("-apply")
	if actual.DryRun || !actual.LiveSetOK || actual.SelectedCarryBytes != dry.SelectedCarryBytes || actual.PacksSelected != dry.PacksSelected || actual.BytesRead > actual.SelectedCarryBytes {
		t.Fatal("native CLI apply", actual, dry)
	}
	for i := range dry.Selected {
		if actual.Selected[i].ID != dry.Selected[i].ID {
			t.Fatal("dry/apply selected identity")
		}
	}
	t.Logf("native CLI actual selected=%d deferred=%d carry=%d actual logical=%d estimated reclaimed=%d actual reclaimed=%d", actual.PacksSelected, actual.PacksDeferred, actual.SelectedCarryBytes, actual.BytesRead, dry.BytesReclaimed, actual.BytesReclaimed)
	s, e = OpenStore(home)
	must(e)
	defer s.Close()
	for k, w := range remain {
		_, g, e := s.GetObject("fixture", k)
		must(e)
		if !bytes.Equal(g, w) {
			t.Fatal("current body", k)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestBacklogCarryBudgetCLI2850(t *testing.T) {
	if os.Getenv("ZERO_CARRY_BUDGET_2850") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runRepack(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(97)
}
