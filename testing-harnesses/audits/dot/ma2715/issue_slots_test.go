package main

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

type ma2715Item struct {
	k int
	v VerifyIssue
}

func ma2715Case(n int, shape string) []ma2715Item {
	var items []ma2715Item
	for i := 0; i < n; i++ {
		if shape == "healthy" || shape == "clustered" && i > 37 || shape == "every-page" && i%1024 != 0 {
			continue
		}
		items = append(items, ma2715Item{i, VerifyIssue{Kind: "integrity", Subject: fmt.Sprint(i), Detail: "first"}})
	}
	return items
}
func ma2715Dense(n int, a []ma2715Item) [][]VerifyIssue {
	v := make([][]VerifyIssue, n)
	for _, x := range a {
		v[x.k] = append(v[x.k], x.v)
	}
	return v
}
func ma2715OutputDense(p [][]VerifyIssue) []VerifyIssue {
	var out []VerifyIssue
	for _, items := range p {
		out = append(out, items...)
	}
	return out
}
func ma2715OutputSlots(p wholeIssueSlots) []VerifyIssue {
	var out []VerifyIssue
	for i := range p.pages {
		page := p.pages[i].Load()
		if page == nil {
			continue
		}
		for _, items := range *page {
			if items != nil {
				out = append(out, *items)
			}
		}
	}
	return out
}
func TestMA2715IssueSlotsStableAndParallel(t *testing.T) {
	for _, n := range []int{0, 1, 1023, 1024, 1025, 16413} {
		for _, shape := range []string{"healthy", "clustered", "every-page", "dense"} {
			want := ma2715Case(n, shape)
			by := make([][]ma2715Item, (n+wholeIssueSlotBlock-1)/wholeIssueSlotBlock)
			for _, v := range want {
				j := v.k / wholeIssueSlotBlock
				by[j] = append(by[j], v)
			}
			p := newWholeIssueSlots(n)
			var wg sync.WaitGroup
			for _, items := range by {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for _, x := range items {
						p.add(x.k, &x.v)
					}
				}()
			}
			wg.Wait()
			if !reflect.DeepEqual(ma2715OutputSlots(p), ma2715OutputDense(ma2715Dense(n, want))) {
				t.Fatal(n, shape)
			}
		}
	}
}

func TestMA2715ConcurrentReportsSharePage(t *testing.T) {
	for range 64 {
		const n = 1025
		p := newWholeIssueSlots(n)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range 32 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				p.add(i, &VerifyIssue{Subject: fmt.Sprint(i)})
			}()
		}
		close(start)
		wg.Wait()
		r := ma2715OutputSlots(p)
		if len(r) != 32 {
			t.Fatal("lost issue", len(r))
		}
		for i, x := range r {
			if x.Subject != fmt.Sprint(i) {
				t.Fatal("issue order", i, x)
			}
		}
	}
}

var ma2715DenseResult [][]VerifyIssue
var ma2715SlotsResult wholeIssueSlots

func BenchmarkMA2715IssueTables(b *testing.B) {
	for _, shape := range []string{"healthy", "clustered", "every-page", "dense"} {
		n := 1 << 20
		if shape == "dense" {
			n = 1 << 14
		}
		a := ma2715Case(n, shape)
		for _, on := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/%t", shape, on), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if !on {
						ma2715DenseResult = ma2715Dense(n, a)
						continue
					}
					v := newWholeIssueSlots(n)
					for _, x := range a {
						v.add(x.k, &x.v)
					}
					ma2715SlotsResult = v
				}
			})
		}
	}
}
