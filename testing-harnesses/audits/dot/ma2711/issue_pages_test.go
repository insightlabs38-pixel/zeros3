package main

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

type ma2711Item struct {
	k int
	v VerifyIssue
}

func ma2711Case(n int, shape string) []ma2711Item {
	var items []ma2711Item
	for i := 0; i < n; i++ {
		if shape == "healthy" || shape == "clustered" && i > 37 || shape == "every-page" && i%1024 != 0 {
			continue
		}
		items = append(items, ma2711Item{i, VerifyIssue{Kind: "integrity", Subject: fmt.Sprint(i), Detail: "first"}})
		if i%11 == 0 {
			items = append(items, ma2711Item{i, VerifyIssue{Kind: "integrity", Subject: fmt.Sprint(i), Detail: "second"}})
		}
	}
	return items
}
func ma2711Dense(n int, a []ma2711Item) [][]VerifyIssue {
	v := make([][]VerifyIssue, n)
	for _, x := range a {
		v[x.k] = append(v[x.k], x.v)
	}
	return v
}
func ma2711OutputDense(p [][]VerifyIssue) []VerifyIssue {
	var out []VerifyIssue
	for _, items := range p {
		out = append(out, items...)
	}
	return out
}
func ma2711OutputPaged(p wholeIssuePages) []VerifyIssue {
	var out []VerifyIssue
	for i := range p.pages {
		page := p.pages[i].Load()
		if page == nil {
			continue
		}
		for _, items := range *page {
			out = append(out, items...)
		}
	}
	return out
}
func TestMA2711IssuePagesStableAndParallel(t *testing.T) {
	for _, n := range []int{0, 1, 1023, 1024, 1025, 16413} {
		for _, shape := range []string{"healthy", "clustered", "every-page", "dense"} {
			want := ma2711Case(n, shape)
			by := make([][]ma2711Item, (n+wholeIssuePageSize-1)/wholeIssuePageSize)
			for _, v := range want {
				j := v.k / wholeIssuePageSize
				by[j] = append(by[j], v)
			}
			p := newWholeIssuePages(n)
			var wg sync.WaitGroup
			for _, items := range by {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for _, x := range items {
						p.add(x.k, x.v)
					}
				}()
			}
			wg.Wait()
			if !reflect.DeepEqual(ma2711OutputPaged(p), ma2711OutputDense(ma2711Dense(n, want))) {
				t.Fatal(n, shape)
			}
		}
	}
}

func TestMA2711ConcurrentReportsSharePage(t *testing.T) {
	for range 64 {
		const n = 1025
		p := newWholeIssuePages(n)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range 32 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				p.add(i, VerifyIssue{Subject: fmt.Sprint(i)})
			}()
		}
		close(start)
		wg.Wait()
		r := ma2711OutputPaged(p)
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

var ma2711DenseResult [][]VerifyIssue
var ma2711PagesResult wholeIssuePages

func BenchmarkMA2711IssueTables(b *testing.B) {
	for _, shape := range []string{"healthy", "clustered", "every-page", "dense"} {
		n := 1 << 20
		if shape == "dense" {
			n = 1 << 14
		}
		a := ma2711Case(n, shape)
		for _, on := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/%t", shape, on), func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					if !on {
						ma2711DenseResult = ma2711Dense(n, a)
						continue
					}
					v := newWholeIssuePages(n)
					for _, x := range a {
						v.add(x.k, x.v)
					}
					ma2711PagesResult = v
				}
			})
		}
	}
}
