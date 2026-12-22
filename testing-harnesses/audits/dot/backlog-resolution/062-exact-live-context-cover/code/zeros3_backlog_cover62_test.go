package main

import (
	"bytes"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func (c *ctxCover) feedStock62(data []byte) {
	if c == nil || len(data) == 0 {
		return
	}
	e := min(len(data), c.w-1)
	head, tail := bytes.Clone(data[:e]), bytes.Clone(data[len(data)-e:])
	var found []int32
	var h uint64
	w := c.w
	for i, b := range data {
		if i >= w {
			h -= uint64(data[i-w]) * c.pow
		}
		h = h*ctxCoverBase + uint64(b)
		if i < w-1 {
			continue
		}
		f := h >> (64 - ctxCoverFilterLog)
		if c.filt[f/64]&(1<<(f%64)) == 0 {
			continue
		}
		for _, p := range c.pos[h] {
			if bytes.Equal(c.ctx[p:int(p)+w], data[i-w+1:i+1]) {
				found = append(found, p)
			}
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.heads, c.tails = append(c.heads, head), append(c.tails, tail)
	for _, p := range found {
		if c.hit[p] {
			continue
		}
		c.hit[p] = true
		for j := int(p); j < int(p)+w; j++ {
			if !c.byte[j] {
				c.byte[j] = true
				c.left--
			}
		}
	}
}

func TestBacklogCover62(t *testing.T) {
	type cohort struct {
		name    string
		ctx     []byte
		records [][]byte
	}
	var cohorts []cohort
	root := os.Getenv("ZEROS3_COVER62_DATA")
	if root != "" {
		for _, sub := range []string{"data", "hold-data"} {
			paths, _ := filepath.Glob(filepath.Join(root, sub, "*.log"))
			slices.Sort(paths)
			for _, p := range paths {
				b, e := os.ReadFile(p)
				if e != nil {
					t.Fatal(e)
				}
				var train, held [][]byte
				for off, j := 0, 0; off < len(b); j++ {
					n := min(16<<10, len(b)-off)
					if j%2 == 0 {
						train = append(train, b[off:off+n])
					} else {
						held = append(held, b[off:off+n])
					}
					off += n
				}
				if len(train) == 0 || len(held) == 0 {
					continue
				}
				ctx := coverPackDict(train, 16<<10)
				if len(ctx) > 0 {
					cohorts = append(cohorts, cohort{filepath.Base(p), ctx, held})
				}
			}
		}
	}
	phrase := "INFO worker completed ordinary task, status=200, region=local\n"
	cohorts = append(cohorts, cohort{"repetitive-control", []byte(strings.Repeat(phrase, 50)), [][]byte{[]byte(strings.Repeat(phrase, 160)), []byte("another ordinary row")}})
	r := rand.New(rand.NewPCG(62, 1))
	random := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return b
	}
	cohorts = append(cohorts, cohort{"random-control", random(16384), [][]byte{random(65536)}})
	for _, c := range cohorts {
		t.Run(c.name, func(t *testing.T) {
			run := func(old bool) (*ctxCover, bool, time.Duration, uint64) {
				v := newCtxCover(c.ctx)
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				for _, p := range c.records {
					if old {
						v.feedStock62(p)
					} else {
						v.feed(p)
					}
				}
				ok := v.complete()
				elapsed := time.Since(at)
				runtime.ReadMemStats(&b)
				return v, ok, elapsed, b.TotalAlloc - a.TotalAlloc
			}
			for trial := 0; trial < 5; trial++ {
				var a, b *ctxCover
				var ao, bo bool
				var ta, tb time.Duration
				var ma, mb uint64
				if trial%2 == 0 {
					a, ao, ta, ma = run(true)
					b, bo, tb, mb = run(false)
				} else {
					b, bo, tb, mb = run(false)
					a, ao, ta, ma = run(true)
				}
				if ao != bo || a.left != b.left || !slices.Equal(a.hit, b.hit) || !slices.Equal(a.byte, b.byte) || !slices.EqualFunc(a.heads, b.heads, bytes.Equal) || !slices.EqualFunc(a.tails, b.tails, bytes.Equal) {
					t.Fatal("coverage differs")
				}
				t.Logf("trial=%d context=%d records=%d complete=%t stock=%s candidate=%s alloc=%d/%d", trial, len(c.ctx), len(c.records), ao, ta, tb, ma, mb)
			}
		})
	}
}

func TestBacklogCover62Concurrent(t *testing.T) {
	r := rand.New(rand.NewPCG(621, 2))
	for trial := 0; trial < 48; trial++ {
		phrase := make([]byte, 19+trial%17)
		for i := range phrase { phrase[i] = byte(r.IntN(7)) }
		ctx := bytes.Repeat(phrase, 1+trial%50)
		if trial%3 == 0 { ctx = append(ctx, []byte("uncovered fragment")...) }
		a,b := newCtxCover(ctx),newCtxCover(ctx)
		records := [][]byte{bytes.Repeat(phrase, 5), bytes.Repeat(phrase, 3), ctx[:min(7,len(ctx))], []byte("unrelated fragment"), []byte("another ordinary row")}
		for _,p := range records { a.feedStock62(p) }
		done := make(chan struct{},len(records))
		for _,p := range records { go func(){ b.feed(p);done<-struct{}{} }() }
		for range records { <-done }
		if a.complete()!=b.complete() || a.left!=b.left || !slices.Equal(a.hit,b.hit) || !slices.Equal(a.byte,b.byte) { t.Fatalf("trial %d: coverage differs",trial) }
	}
}
