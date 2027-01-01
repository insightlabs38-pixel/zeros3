//go:build df257lab

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Costs of relations over a store of TPC-H collections (DF257_STORE and its .ids.json), in process: DF257_PLANS is a file of lines
// NAME<tab>BUDGETS IN MiB, comma-separated, -N: without a spill file<tab>PLAN, where @table stands for a collection's ID. Each is run
// DF257_ROUNDS times, in turns, after a run that is not counted. What is reported is the median.
func TestDF257LabCosts(t *testing.T) {
	dir := os.Getenv("DF257_STORE")
	ids := map[string]string{}
	b, err := os.ReadFile(dir + ".ids.json")
	mustOK(t, err)
	mustOK(t, json.Unmarshal(b, &ids))
	s, err := OpenStoreShared(dir)
	mustOK(t, err)
	defer s.Close()
	text, err := os.ReadFile(os.Getenv("DF257_PLANS"))
	mustOK(t, err)
	rounds := 3
	fmt.Sscan(os.Getenv("DF257_ROUNDS"), &rounds)
	type run struct {
		name  string
		limit int64
		q     Relation
		wall  []float64
		cpu   []float64
		first []float64
		heap  []float64
		res   *RelationResult
		err   error
	}
	var runs []*run
	for _, l := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		f := strings.Split(l, "\t")
		for t, id := range ids {
			f[2] = strings.ReplaceAll(f[2], "@"+t+"\"", id+"\"")
		}
		for _, m := range strings.Split(f[1], ",") {
			r := &run{name: f[0]}
			fmt.Sscan(m, &r.limit)
			r.q.Version = 1
			mustOK(t, json.Unmarshal([]byte(f[2]), &r.q.Plan))
			r.q.Memory = r.limit << 20
			if none := int64(0); r.limit < 0 {
				r.q.Memory, r.q.MaxSpill = -r.limit<<20, &none
			}
			runs = append(runs, r)
		}
	}
	bagGrants.host = 8 << 30 // one query at a time here
	for round := range rounds + 1 {
		for _, r := range runs {
			runtime.GC()
			debug.FreeOSMemory()
			sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
			metrics.Read(sample)
			base, top := sample[0].Value.Uint64(), uint64(0)
			stop, done := make(chan bool), make(chan bool)
			go func() {
				defer close(done)
				for tick := time.NewTicker(2 * time.Millisecond); ; {
					select {
					case <-stop:
						return
					case <-tick.C:
						metrics.Read(sample)
						top = max(top, sample[0].Value.Uint64())
					}
				}
			}()
			var u0, u1 syscall.Rusage
			syscall.Getrusage(syscall.RUSAGE_SELF, &u0)
			t0, first := time.Now(), 0.0
			r.res, r.err = s.Relate(context.Background(), &r.q, func([]tqField, []RecordsAt) error { return nil }, func(*bagBatch) error {
				if first == 0 {
					first = time.Since(t0).Seconds()
				}
				return nil
			})
			wall := time.Since(t0).Seconds()
			syscall.Getrusage(syscall.RUSAGE_SELF, &u1)
			close(stop)
			<-done
			if round > 0 {
				sec := func(a, b syscall.Timeval) float64 { return float64(b.Nano()-a.Nano()) / 1e9 }
				r.wall, r.first = append(r.wall, wall), append(r.first, first)
				r.cpu, r.heap = append(r.cpu, sec(u0.Utime, u1.Utime)+sec(u0.Stime, u1.Stime)), append(r.heap, float64(top-min(top, base))/(1<<20))
			}
		}
	}
	mid := func(x []float64) float64 {
		best := x[0]
		for _, v := range x { // the median of a few
			less := 0
			for _, w := range x {
				less += b2i(w < v)
			}
			if less == len(x)/2 {
				best = v
			}
		}
		return best
	}
	fmt.Printf("%-52s %7s %9s %7s %7s %7s %8s %8s %8s %8s\n", "relation", "MiB", "rows", "s", "cpu s", "first s", "charged", "heap MiB", "written", "read")
	for _, r := range runs {
		if r.err != nil {
			fmt.Printf("%-52s %7d %v\n", r.name, r.limit, r.err)
			continue
		}
		fmt.Printf("%-52s %7d %9d %7.2f %7.2f %7.3f %8.1f %8.1f %8.1f %8.1f\n", r.name, r.limit, r.res.Rows, mid(r.wall), mid(r.cpu), mid(r.first), float64(r.res.Peak)/(1<<20), mid(r.heap), float64(r.res.Spilled)/(1<<20), float64(r.res.Reread)/(1<<20))
		if os.Getenv("DF257_PLAN") != "" {
			b, _ := json.Marshal(r.res.Plan)
			fmt.Println(string(b))
		}
	}
}
