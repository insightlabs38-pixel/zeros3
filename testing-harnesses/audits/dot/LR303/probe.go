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
		case "scattered":
			prefix = fmt.Sprintf("%c/%03d/", 'A'+rune(i%26), i/26) + strings.Repeat("a", i+1)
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
	type arm struct {
		name string
		f    func(rootScope, string, string) tier
	}
	arms := []arm{{"old", old.resolve}, {"selected", current.resolve}}
	for _, build := range []struct {
		name string
		f    func(*tierResolver) func(rootScope, string, string) tier
	}{
		{"stem", sharedStem303}, {"radix", radix303}, {"interval", intervals303},
	} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		start := cpu()
		f := build.f(&current)
		cost := cpu() - start
		runtime.ReadMemStats(&b)
		fmt.Printf("LR303 build=%s shape=%s lengths=%d cpuNS=%d allocB=%d\n", build.name, shape, n, cost.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
		arms = append(arms, arm{build.name, f})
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
			for _, arm := range arms {
				if got := arm.f(scopeCurrent, "b", k); got != a {
					panic(fmt.Sprintf("placement mismatch %s %s %q", shape, arm.name, k))
				}
			}
			expected += int(a)
			keys[i] = k
		}
		order := slices.Clone(arms)
		if reverse {
			slices.Reverse(order)
		}
		two := slices.Clone(order)
		slices.Reverse(two)
		order = append(order, two...)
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
			fmt.Printf("LR303 shape=%s lengths=%d queries=%s arm=%s sample=%d count=%d cpuNS=%d exact=%d\n", shape, n, kind, el.name, j, len(keys)*reps, cost.Nanoseconds(), s)
		}
	}
}

func checkBoundary303() {
	words := []string{"/", "a", "b", "z", "é", "🐹"}
	rules := []tierPolicyRule{{Scope: "current", Bucket: "b", Tier: "cold"}, {Scope: "current", Tier: "warm"}}
	set := map[string]bool{}
	appendRule := func(k string, i int) {
		if !set[k] {
			set[k] = true
			rules = append(rules, tierPolicyRule{Scope: "current", Bucket: "b", Prefix: k, Tier: []string{"hot", "warm", "cold"}[i%3]})
		}
	}
	for i, a := range words {
		appendRule(a, i)
		for j, b := range words {
			appendRule(a+b, i+j)
			for k, c := range words {
				if (i+j+k)%4 == 0 {
					appendRule(a+b+c, i+j+k)
				}
			}
		}
	}
	p := tierPolicy{rules: rules}
	o, c := p.oldResolver(), p.resolver()
	for _, f := range []func(rootScope, string, string) tier{c.resolve, sharedStem303(&c), radix303(&c), intervals303(&c)} {
		for sc := range numScopes {
			for _, bucket := range []string{"b", "unknown"} {
				if f(sc, bucket, "") != o.resolve(sc, bucket, "") {
					panic("empty fallback")
				}
				for _, a := range words {
					for _, b := range words {
						for _, c := range words {
							for _, d := range words {
								k := a + b + c + d
								if f(sc, bucket, k) != o.resolve(sc, bucket, k) {
									panic(fmt.Sprintf("boundary mismatch %q", k))
								}
							}
						}
					}
				}
			}
		}
	}
	fmt.Println("LR303 boundary exact on ASCII/Unicode, all scopes, missing buckets and empty fallback")
}

func main() {
	checkBoundary303()
	reverse := os.Getenv("MA629_REVERSE") == "1"
	lengths := []int{1, 8, 32, 128, 512}
	if reverse {
		slices.Reverse(lengths)
	}
	for _, n := range lengths {
		for _, s := range []string{"vary", "nested", "fixed", "scattered"} {
			run(s, n, reverse)
		}
	}
}
