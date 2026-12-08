package main

import (
	"fmt"
	"os"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

func cpu() time.Duration {
	var u syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &u); e != nil {
		panic(e)
	}
	return time.Duration(u.Utime.Nano() + u.Stime.Nano())
}

func run(shape string, n int, reverse bool) {
	tiers := []string{"hot", "warm", "cold"}
	rules := []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "current", Tier: "warm"}}
	stem := "schema/schema/"
	for i := 0; i < n; i++ {
		var prefix string
		switch shape {
		case "fixed":
			prefix = fmt.Sprintf("%s%04d/", stem, i)
		case "vary":
			// A late mismatch against each prefix, without making
			// equal-length strings or arbitrary duplicate selectors.
			prefix = stem + strings.Repeat("a", i+1) + "!"
		case "nested":
			prefix = stem + strings.Repeat("a", i+1)
		}
		rules = append(rules, tierPolicyRule{Scope: "current", Bucket: "b", Prefix: prefix, Tier: tiers[i%3]})
	}
	p := tierPolicy{rules: rules}
	old, current := p.oldResolver(), p.resolver()
	if n >= 32 && current.index620 == nil {
		panic("expected actual indexed route")
	}
	kinds := []string{"early", "late", "hit"}
	if reverse {
		slices.Reverse(kinds)
	}
	for _, kind := range kinds {
		keys := make([]string, 1024)
		var expected int
		for i := range keys {
			k := ""
			switch kind {
			case "early":
				k = "unrelated/" + strings.Repeat("x", 850) + fmt.Sprintf("%04d", i)
			case "late":
				k = stem + strings.Repeat("a", 850) + fmt.Sprintf("%04d", i)
			case "hit":
				idx := i % n
				k = rules[idx+2].Prefix + strings.Repeat("z", 128)
			}
			a := old.resolve(scopeCurrent, "b", k)
			if got := current.resolve(scopeCurrent, "b", k); got != a {
				panic("exact placement drift")
			}
			expected += int(a)
			keys[i] = k
		}
		type arm struct {
			name string
			f    func(rootScope, string, string) tier
		}
		order := []arm{{"old", old.resolve}, {"selected", current.resolve}, {"selected", current.resolve}, {"old", old.resolve}}
		if reverse {
			order = []arm{order[1], order[0], order[3], order[2]}
		}
		for j, el := range order {
			runtime.GC()
			const reps = 12
			at := cpu()
			s := 0
			for range reps {
				for _, k := range keys {
					s += int(el.f(scopeCurrent, "b", k))
				}
			}
			cost := cpu() - at
			if s != expected*reps {
				panic("verdict drift")
			}
			fmt.Printf("MA629 shape=%s lengths=%d queries=%s arm=%s sample=%d count=%d cpuNS=%d exact=%d\n", shape, n, kind, el.name, j, len(keys)*reps, cost.Nanoseconds(), s)
		}
	}
}

func main() {
	reverse := os.Getenv("MA629_REVERSE") == "1"
	lengths := []int{1, 8, 32, 128, 512}
	if reverse {
		slices.Reverse(lengths)
	}
	for _, n := range lengths {
		for _, s := range []string{"vary", "nested", "fixed"} {
			run(s, n, reverse)
		}
	}
}
