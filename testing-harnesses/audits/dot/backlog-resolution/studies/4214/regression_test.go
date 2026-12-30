package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestBacklogExactKeyTemplateScratch4214(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type row struct {
		File, ContentSHA string
		Offset, Size     int64
		Keys, Postings   int
	}
	var mf []row
	var held struct {
		Go                               string
		Rows                             []row
		IdentifierOccurrences, PathCount int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4204/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &mf))
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZS4204_FIXTURES"), "pages.bin"))
	must(e)
	b, e = os.ReadFile("/tmp/zs-resume/studies/4213/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &held))
	if held.Go != "go1.27.0" || held.IdentifierOccurrences != 930974 || held.PathCount != 12017 {
		t.Fatal("held source")
	}
	ext, e := os.ReadFile(os.Getenv("ZS4213_HOLDOUT"))
	must(e)
	l := ExactKeyPageLimits{Keys: 32768, Postings: 1 << 20, KeyBytes: 1 << 20, PayloadBytes: 4 << 20, WireBytes: 4 << 20, TotalKeyBytes: 16 << 20}
	type corpus struct {
		name   string
		pages  [][]ExactKeyPageEntry
		hashes [][32]byte
	}
	var groups []corpus
	for _, set := range []struct {
		m    []row
		b    []byte
		fast bool
	}{{mf, raw, true}, {held.Rows, ext, false}} {
		for _, m := range set.m {
			name := m.File
			if set.fast {
				name = "actual-fastq"
			}
			if len(groups) == 0 || groups[len(groups)-1].name != name {
				groups = append(groups, corpus{name: name})
			}
			g := &groups[len(groups)-1]
			p := set.b[m.Offset : m.Offset+m.Size]
			h := sha256.Sum256(p)
			if fmt.Sprintf("%x", h) != m.ContentSHA {
				t.Fatal("actual canonical")
			}
			c := exactKeyCursor{p: p}
			var a []ExactKeyPageEntry
			for i := 0; i < m.Keys; i++ {
				n, e := c.count(l.KeyBytes)
				must(e)
				k, e := c.take(n)
				must(e)
				n, e = c.count(l.Postings)
				must(e)
				o := make([]uint64, n)
				for j := range o {
					o[j], e = c.u()
					must(e)
				}
				a = append(a, ExactKeyPageEntry{bytes.Clone(k), o})
			}
			if c.at != len(p) {
				t.Fatal("extent")
			}
			g.pages = append(g.pages, a)
			g.hashes = append(g.hashes, h)
		}
	}
	for _, g := range groups {
		t.Run(g.name, func(t *testing.T) {
			var expected [][32]byte
			keys := 0
			for i, a := range g.pages {
				stock, e := backlog4214StockTemplate(ctx, a, l)
				must(e)
				new, e := exactKeyTemplate(ctx, a, l)
				must(e)
				if !bytes.Equal(stock, new) {
					t.Fatal("template wire parity", i)
				}
				expected = append(expected, sha256.Sum256(stock))
				keys += len(a)
				w, h, e := EncodeExactKeyPage(ctx, a, l)
				must(e)
				if h != g.hashes[i] {
					t.Fatal("source proof")
				}
				got, e := DecodeExactKeyPage(ctx, w, h, l)
				must(e)
				if len(got) != len(a) {
					t.Fatal("entry count")
				}
				for j := range a {
					if !bytes.Equal(got[j].Key, a[j].Key) || !reflect.DeepEqual(got[j].Ordinals, a[j].Ordinals) {
						t.Fatal("complete original entries")
					}
				}
			}
			for r := 0; r < 3; r++ {
				for j := 0; j < 2; j++ {
					new := (r+j)%2 != 0
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					stamp := time.Now()
					for i, x := range g.pages {
						var p []byte
						var e error
						if new {
							p, e = exactKeyTemplate(ctx, x, l)
						} else {
							p, e = backlog4214StockTemplate(ctx, x, l)
						}
						must(e)
						if sha256.Sum256(p) != expected[i] {
							t.Fatal("timed output")
						}
					}
					ns := time.Since(stamp).Nanoseconds()
					runtime.ReadMemStats(&b)
					t.Logf("actual %s run=%d reused=%t pages=%d keys=%d ns=%d alloc=%d mallocs=%d", g.name, r, new, len(g.pages), keys, ns, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
