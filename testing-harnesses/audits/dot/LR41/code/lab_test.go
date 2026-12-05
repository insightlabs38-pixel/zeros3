package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"syscall"
	"testing"
)

func TestLR41NativeIndex(t *testing.T) {
	data := os.Getenv("LR41_DATA")
	var mu sync.Mutex
	var trace, builds []string
	var counters [256]int64
	var costs, work, usedBudget int64
	var cpu0, cpuNS int64
	var advisedValid bool
	var advisedRequests, advisedRemaining int
	cpu := func() int64 {
		var r syscall.Rusage
		if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
			return 0
		}
		return r.Utime.Nano() + r.Stime.Nano()
	}
	lr41AdviceResult = func(ok bool, used, left int) { advisedValid, advisedRequests, advisedRemaining = ok, used, left }

	row := func(a byte, k [32]byte, n int64) {
		mu.Lock()
		defer mu.Unlock()
		counters[a]++
		if a == 'B' {
			costs += n
		}
		if data != "" {
			trace = append(trace, fmt.Sprintf("%c %x %d", a, k, n))
		}
	}
	cost := func(k [32]byte, size, slots int, ns int64) {
		mu.Lock()
		defer mu.Unlock()
		work += ns
		if data != "" {
			builds = append(builds, fmt.Sprintf("%x\t%d\t%d\t%d", k, size, slots, ns))
		}
	}
	lr41Observer = func(a byte, e *rgEval, ids []int32) {
		if a == 'A' && e.g.xidx != nil {
			cpu0 = cpu()
			c := e.g.xidx
			c.mu.Lock()
			if value := os.Getenv("LR41_CONTROL_MIB"); value != "" {
				mib, err := strconv.ParseInt(value, 10, 64)
				if err != nil || mib != 96 {
					t.Fatal("budget control accepts 96 MiB only")
				}
				c.budget = mib << 20
			}
			usedBudget = c.budget

			row('Q', [32]byte{}, c.budget)
			for _, sha := range c.order {
				row('I', sha, c.m[sha].cost)
			}
			c.mu.Unlock()
			lr41Trace, lr41Build = row, cost
		}
		if a == 'Z' {
			cpuNS = cpu() - cpu0
			lr41Trace, lr41Build = nil, nil
		}
	}
	defer func() { lr41Observer = nil; lr41AdviceResult = nil; lr41Trace, lr41Build = nil, nil }()
	TestMA65NativePublication(t)
	if counters['M'] != counters['B'] {
		t.Fatalf("miss/build receipt differs: %d %d", counters['M'], counters['B'])
	}
	t.Logf("LR41INDEX builds=%d build_B=%d build_ns=%d hits=%d joins=%d bypasses=%d evictions=%d union=%d seed=%d budget=%d", counters['B'], costs, work, counters['H'], counters['J'], counters['D'], counters['E'], counters['U'], counters['I'], usedBudget)
	t.Logf("LR41PHASE cpu_ns=%d advised=%d remaining=%d valid=%t", cpuNS, advisedRequests, advisedRemaining, advisedValid)

	if data != "" {
		write := func(file string, rows []string) {
			r, err := os.Create(file)
			mustOK(t, err)
			for _, x := range rows {
				_, err = fmt.Fprintln(r, x)
				mustOK(t, err)
			}
			mustOK(t, r.Close())
		}
		write(data+".tape", trace)
		write(data+".cost.tsv", builds)
	}
}
