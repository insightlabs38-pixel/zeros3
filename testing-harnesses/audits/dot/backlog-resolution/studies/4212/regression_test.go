package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

func TestBacklogExactEndpointDirectory4212(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var mf []struct {
		File, ContentSHA string
		Offset, Size     int64
		Keys, Postings   int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4204/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &mf))
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4204_FIXTURES"), "pages.bin"))
	must(e)
	l := ExactKeyPageLimits{Keys: 32768, Postings: 32768, KeyBytes: 1 << 20, PayloadBytes: 4 << 20, WireBytes: 4 << 20, TotalKeyBytes: 16 << 20}
	type bounds struct{ First, Last []byte }
	same := func(a, b []bounds) bool {
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			if !bytes.Equal(a[i].First, b[i].First) || !bytes.Equal(a[i].Last, b[i].Last) {
				return false
			}
		}
		return true
	}
	type cohort struct {
		name string
		a    []bounds
	}
	var cohorts []cohort
	for _, m := range mf {
		p := raw[m.Offset : m.Offset+m.Size]
		h := sha256.Sum256(p)
		if fmt.Sprintf("%x", h) != m.ContentSHA {
			t.Fatal("producer")
		}
		c := exactKeyCursor{p: p}
		var q bounds
		for i := 0; i < m.Keys; i++ {
			n, e := c.count(l.KeyBytes)
			must(e)
			k, e := c.take(n)
			must(e)
			n, e = c.count(l.Postings)
			must(e)
			for j := 0; j < n; j++ {
				_, e = c.u()
				must(e)
			}
			if i == 0 {
				q.First = bytes.Clone(k)
			}
			q.Last = bytes.Clone(k)
		}
		if c.at != len(p) {
			t.Fatal("extent")
		}
		if len(cohorts) == 0 || cohorts[len(cohorts)-1].name != m.File {
			cohorts = append(cohorts, cohort{name: m.File})
		}
		x := &cohorts[len(cohorts)-1]
		x.a = append(x.a, q)
	}
	largest := cohorts[0]
	for _, x := range cohorts {
		if len(x.a) > len(largest.a) {
			largest = x
		}
	}
	scaled := cohort{name: "controlled-16-namespace-" + largest.name}
	for i := 0; i < 16; i++ {
		prefix := []byte{byte(i), 0}
		for _, q := range largest.a {
			scaled.a = append(scaled.a, bounds{append(bytes.Clone(prefix), q.First...), append(bytes.Clone(prefix), q.Last...)})
		}
	}
	cohorts = append(cohorts, scaled)
	type page struct {
		wire []byte
		sha  [32]byte
		n    int
	}
	makePage := func(a []bounds) page {
		var entries []ExactKeyPageEntry
		for i, q := range a {
			if bytes.Compare(q.First, q.Last) > 0 || i > 0 && bytes.Compare(a[i-1].Last, q.First) >= 0 {
				t.Fatal("directory order")
			}
			add := func(k []byte, o uint64) {
				if len(entries) > 0 && bytes.Equal(entries[len(entries)-1].Key, k) {
					entries[len(entries)-1].Ordinals = append(entries[len(entries)-1].Ordinals, o)
				} else {
					entries = append(entries, ExactKeyPageEntry{bytes.Clone(k), []uint64{o}})
				}
			}
			add(q.First, uint64(2*i))
			add(q.Last, uint64(2*i+1))
		}
		w, h, e := EncodeExactKeyPage(ctx, entries, l)
		must(e)
		return page{w, h, len(a)}
	}
	decode := func(p page) []bounds {
		a, e := DecodeExactKeyPage(ctx, p.wire, p.sha, l)
		must(e)
		out := make([]bounds, p.n)
		next := 0
		for _, q := range a {
			for _, o := range q.Ordinals {
				if o != uint64(next) || next >= 2*p.n {
					t.Fatal("endpoint role")
				}
				if next&1 == 0 {
					out[next/2].First = bytes.Clone(q.Key)
				} else {
					out[next/2].Last = bytes.Clone(q.Key)
				}
				next++
			}
		}
		if next != 2*p.n {
			t.Fatal("endpoint inventory")
		}
		return out
	}
	route := func(a []bounds, k []byte) int {
		i := sort.Search(len(a), func(i int) bool { return bytes.Compare(a[i].Last, k) >= 0 })
		if i == len(a) || bytes.Compare(a[i].First, k) > 0 {
			return -1
		}
		return i
	}
	for _, c := range cohorts {
		t.Run(c.name, func(t *testing.T) {
			a := c.a
			full := makePage(a)
			decoded := decode(full)
			if !same(a, decoded) {
				t.Fatal("full exact")
			}
			rng := rand.New(rand.NewSource(4212))
			var queries [][]byte
			for i := 0; i < 256; i++ {
				q := a[rng.Intn(len(a))]
				if i%2 == 0 {
					queries = append(queries, q.First)
				} else {
					queries = append(queries, q.Last)
				}
			}
			for i := 0; i+1 < len(a); i++ {
				q := append(bytes.Clone(a[i].Last), 0)
				if bytes.Compare(q, a[i+1].First) < 0 {
					queries = append(queries, q)
				}
			}
			queries = append(queries, []byte{}, append(bytes.Clone(a[len(a)-1].Last), 255))
			for _, width := range []int{32, 128, 512} {
				var pages []page
				var tops []bounds
				var sum int
				for start := 0; start < len(a); start += width {
					end := min(len(a), start+width)
					p := makePage(a[start:end])
					if !same(decode(p), a[start:end]) {
						t.Fatal("partition proof")
					}
					pages = append(pages, p)
					tops = append(tops, bounds{a[start].First, a[end-1].Last})
					sum += len(p.wire)
				}
				top := makePage(tops)
				t0 := decode(top)
				if !same(t0, tops) {
					t.Fatal("top proof")
				}
				var reads, bytesRead, rejected int
				for _, k := range queries {
					want := route(a, k)
					j := route(t0, k)
					got := -1
					if j >= 0 {
						reads++
						bytesRead += len(pages[j].wire)
						q := decode(pages[j])
						n := route(q, k)
						if n >= 0 {
							got = j*width + n
						}
					} else {
						rejected++
					}
					if got != want {
						t.Fatal("route", width, want, got)
					}
				}
				t.Logf("actual_or_control pages=%d width=%d full=%d top=%d partitions=%d/%d query=%d coldPartitionReads=%d coldPartitionBytes=%d topRejects=%d", len(a), width, len(full.wire), len(top.wire), len(pages), sum, len(queries), reads, bytesRead, rejected)
			}
		})
	}
}
