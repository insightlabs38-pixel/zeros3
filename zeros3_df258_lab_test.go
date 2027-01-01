//go:build df258lab

package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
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

// Controlled tables: how much an expression selects, how rows lie, how wide they are, and how frequent the values are that join.
// Each way is taken warm; the chosen one should be near the best.
func TestDF258Sweep(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	r := rand.New(rand.NewPCG(1, 2582))
	const n = 120_000
	zipf, flat := rand.NewZipf(r, 1.2, 1, 19_999), r.Perm(n)
	wide := strings.Repeat("The quick brown fox. ", 120)
	load := func(schema string, n int, row func(i int) string) string {
		root := must2(s.TypedCreate(df244Schema(t, schema), ""))
		for at := 0; at < n; at += 20_000 {
			b := &TypedBatch{}
			for i := at; i < min(n, at+20_000); i++ {
				b.Raw = append(b.Raw, json.RawMessage(`{"op":"put","row":`+row(i)+`}`))
			}
			must2(s.TypedCommit(root.ID, b))
		}
		return root.ID
	}
	facts := load(`{"fields":[{"name":"id","type":"int64"},{"name":"near","type":"int64"},{"name":"any","type":"int64"},{"name":"often","type":"int32"},{"name":"once","type":"int32"},{"name":"v","type":"float64"}],"key":["id"]}`, n, func(i int) string {
		return fmt.Sprintf(`{"id":%d,"near":%d,"any":%d,"often":%d,"once":%d,"v":%g}`, i, i+r.IntN(200), flat[i], zipf.Uint64(), flat[i]%20_000, float64(r.IntN(1e6))/1e3)
	})
	dims := load(`{"fields":[{"name":"id","type":"int32"},{"name":"part","type":"int32"},{"name":"name","type":"text"},{"name":"text","type":"text"}],"key":["id"]}`, 20_000, func(i int) string {
		return fmt.Sprintf(`{"id":%d,"part":%d,"name":"name %d","text":%q}`, i, i*7919%1000, i, fmt.Sprint(i)+wide)
	})
	for _, c := range []struct{ id, f string }{{facts, "any"}, {facts, "once"}} {
		must2(s.IndexCreate(IndexDef{Source: c.id, Fields: []IndexField{{Path: c.f}}}, IndexRefreshOptions{}))
	}
	type ask struct{ name, text string }
	var asks []ask
	for _, k := range []int{12, 120, 1200, 12_000, 60_000} {
		for _, f := range []string{"near", "any"} {
			asks = append(asks, ask{fmt.Sprintf("%s %d", f, k), fmt.Sprintf(`{"version":1,"tables":[{"as":"f","from":{"id":%q},"where":{"field":%q,"op":"lt","value":%d}}],"aggregate":[{"op":"count"},{"op":"max","field":"f.v"}]}`, facts, f, k)})
		}
	}
	for _, k := range []int{1, 20, 200, 1000} {
		for _, f := range []string{"often", "once"} {
			asks = append(asks, ask{fmt.Sprintf("join %s %d", f, k), fmt.Sprintf(`{"version":1,"tables":[{"as":"f","from":{"id":%q}},{"as":"d","from":{"id":%q},"where":{"field":"part","op":"lt","value":%d}}],"join":[{"left":"f.%s","right":"d.id"}],"aggregate":[{"op":"count"},{"op":"max","field":"f.v"}]}`, facts, dims, k, f)})
		}
	}
	for _, k := range []int{1, 100, 1000} {
		for _, l := range []int{10, 2000} {
			asks = append(asks, ask{fmt.Sprintf("wide %d of %d", l, k*20), fmt.Sprintf(`{"version":1,"tables":[{"as":"d","from":{"id":%q},"where":{"field":"part","op":"lt","value":%d}}],"select":["d.id","d.name","d.text"],"order":[{"field":"d.name"}],"limit":%d}`, dims, k, l)})
		}
	}
	ways := []struct {
		name string
		f    *PlanForce
	}{{"chosen", nil}, {"scan", &PlanForce{Access: map[string]string{"f": "all", "d": "all"}, Join: "hash"}}, {"index", &PlanForce{Access: map[string]string{"f": "index"}}}, {"hash", &PlanForce{Join: "hash"}},
		{"lookup", &PlanForce{Join: "lookup"}}, {"before", &PlanForce{Fields: "before"}}, {"with", &PlanForce{Fields: "with"}}, {"after", &PlanForce{Fields: "after"}}}
	sums := map[string][2]float64{}
	fmt.Printf("%-16s %9s", "run ms, median", "first")
	for _, w := range ways {
		fmt.Printf(" %8s", w.name)
	}
	fmt.Println("  chosen/best  plan ms")
	for _, a := range asks {
		runs, plan := make([][]float64, len(ways)), 0.0
		first := 0.0
		for round := range 7 {
			for i, w := range ways {
				var q PlanRequest
				mustOK(t, json.Unmarshal([]byte(a.text), &q))
				if q.Force = w.f; w.f != nil && (len(q.Tables) == 1 && w.f.Join != "" && w.name != "scan" || len(q.Aggregate) > 0 && w.f.Fields != "") {
					continue
				}
				if q.Force != nil && len(q.Tables) == 1 {
					f := *q.Force
					f.Access = map[string]string{}
					if x := w.f.Access[q.Tables[0].As]; x != "" {
						f.Access[q.Tables[0].As] = x
					}
					q.Force = &f
				} else if q.Force != nil && w.name == "index" {
					continue
				}
				_, res, err := df258Ask(t, s, &q)
				if err != nil {
					continue
				}
				if i == 0 && round == 0 {
					first = res.RunMS
					continue
				}
				if runs[i] = append(runs[i], res.RunMS); i == 0 {
					plan = res.PlanMS
				}
			}
		}
		fmt.Printf("%-16s %9.2f", a.name, first)
		best, mine := 1e18, 0.0
		for i := range ways {
			if len(runs[i]) == 0 {
				fmt.Printf(" %8s", "-")
				continue
			}
			slices.Sort(runs[i])
			m := runs[i][len(runs[i])/2]
			if fmt.Printf(" %8.2f", m); i == 0 {
				mine = m
			}
			best = min(best, m)
		}
		fmt.Printf("  %11.2f  %7.2f\n", mine/best, plan)
		x := sums["all"]
		sums["all"] = [2]float64{x[0] + mine, x[1] + best}
	}
	fmt.Printf("all: chosen %.1f ms, the best of each %.1f ms\n", sums["all"][0], sums["all"][1])
}
