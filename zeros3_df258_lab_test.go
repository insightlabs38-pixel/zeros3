//go:build df258lab

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
)

func df258CPU() float64 {
	var u syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &u)
	return float64(u.Utime.Sec+u.Stime.Sec)*1e3 + float64(u.Utime.Usec+u.Stime.Usec)/1e3
}

// DF258_STORE has the tables, DF258_ASK a directory of requests (code/queries.py), DF258_OUT takes the answers. Every way of every request is
// carried out in turn, DF258_ROUNDS times; all answers of a request must be one.
func TestDF258Lab(t *testing.T) {
	files, _ := filepath.Glob(os.Getenv("DF258_ASK") + "/*.json")
	rounds := 5
	fmt.Sscan(os.Getenv("DF258_ROUNDS"), &rounds)
	ways := []struct {
		name string
		f    *PlanForce
	}{{"chosen", nil}, {"again", nil}, {"written", &PlanForce{Join: "hash", Fields: "with"}}, {"before", &PlanForce{Fields: "before"}}, {"with", &PlanForce{Fields: "with"}},
		{"after", &PlanForce{Fields: "after"}}, {"hash", &PlanForce{Join: "hash"}}, {"lookup", &PlanForce{Join: "lookup"}}, {"scan", &PlanForce{}}, {"index", &PlanForce{}}}
	fmt.Printf("%-12s %-8s %9s %9s %9s %9s %10s %9s  %s\n", "request", "way", "plan ms", "run ms", "worst ms", "cpu ms", "rows read", "MB held", "least..likely..greatest, were | price ms")
	for _, file := range files {
		s, err := OpenStoreShared(os.Getenv("DF258_STORE")) // for each request a store that knows nothing
		mustOK(t, err)
		b, err := os.ReadFile(file)
		mustOK(t, err)
		name := strings.TrimSuffix(filepath.Base(file), ".json")
		type run struct{ plan, run, cpu float64 }
		runs := make([][]run, len(ways))
		last := make([]*PlanResult, len(ways))
		answer := ""
		for round := range rounds {
			for i, w := range ways {
				if w.name == "chosen" && round > 0 {
					continue
				}
				var q PlanRequest
				mustOK(t, json.Unmarshal(b, &q))
				if w.f != nil {
					f := *w.f
					f.Access = map[string]string{}
					if w.name == "written" {
						for _, x := range q.Tables {
							f.Order = append(f.Order, x.As)
							f.Access[x.As] = "all"
						}
						q.Sample = -1
					}
					if w.name == "scan" || w.name == "index" {
						f.Access[q.Tables[0].As] = map[string]string{"scan": "all", "index": "index"}[w.name]
					}
					q.Force = &f
				}
				c := df258CPU()
				got, res, err := df258Ask(t, s, &q)
				if err != nil {
					if round == 0 && !strings.Contains(err.Error(), "force") {
						fmt.Printf("%-12s %-8s %v\n", name, w.name, err)
					}
					continue
				}
				runs[i] = append(runs[i], run{res.PlanMS, res.RunMS, df258CPU() - c})
				for _, a := range res.Aggregates {
					got = append(got, string(a))
				}
				if x := strings.Join(got, "\n"); answer == "" {
					answer = x
				} else if x != answer {
					t.Fatalf("%s %s: another answer", name, w.name)
				}
				last[i] = res
			}
		}
		for i, w := range ways {
			if len(runs[i]) == 0 {
				continue
			}
			med := func(f func(run) float64) (m, most float64) {
				var l []float64
				for _, r := range runs[i] {
					l = append(l, f(r))
				}
				slices.Sort(l)
				return l[len(l)/2], l[len(l)-1]
			}
			p, _ := med(func(r run) float64 { return r.plan })
			x, most := med(func(r run) float64 { return r.run })
			c, _ := med(func(r run) float64 { return r.cpu })
			read, held := int64(0), int64(0)
			last[i].Plan.each(func(n *PlanNode) { read += n.RowsRead; held += n.Memory })
			e := last[i].Plan
			fmt.Printf("%-12s %-8s %9.2f %9.2f %9.2f %9.2f %10d %9.2f  %.0f..%.0f..%.0f, %d | %.1f\n", name, w.name, p, x, most, c, read, float64(held)/1e6, e.Estimate[0], e.Estimate[1], e.Estimate[2], e.Rows, e.Cost)
		}
		if out := os.Getenv("DF258_OUT"); out != "" {
			mustOK(t, os.WriteFile(filepath.Join(out, name+".ans"), []byte(answer), 0o644))
		}
		mustOK(t, s.Close())
	}
}

// How long planning takes once samples are there, and what the prices have become.
func TestDF258PlanOnly(t *testing.T) {
	s, err := OpenStoreShared(os.Getenv("DF258_STORE"))
	mustOK(t, err)
	defer s.Close()
	files, _ := filepath.Glob(os.Getenv("DF258_ASK") + "/*.json")
	n := 30
	fmt.Sscan(os.Getenv("DF258_ROUNDS"), &n)
	for _, file := range files {
		b, err := os.ReadFile(file)
		mustOK(t, err)
		var l []float64
		for i := range n {
			var q PlanRequest
			mustOK(t, json.Unmarshal(b, &q))
			q.Explain = i > 1
			_, res, err := df258Ask(t, s, &q)
			mustOK(t, err)
			if i > 1 {
				l = append(l, res.PlanMS)
			}
		}
		slices.Sort(l)
		fmt.Printf("%-12s plan ms, median %.2f, most %.2f\n", filepath.Base(file), l[len(l)/2], l[len(l)-1])
	}
	p := s.vols.plans.prices.now(false)
	for i, x := range p {
		fmt.Printf("%s %.1f ns (began %.1f, %d measured)\n", qpWorkNames[i], x, qpPriors[i], s.vols.plans.prices.runs[i])
	}
}
