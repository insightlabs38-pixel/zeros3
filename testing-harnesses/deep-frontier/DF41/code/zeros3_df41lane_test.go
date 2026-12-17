//go:build df41

package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestDF41Lane replays a chronological F19 trace (DF41_TRACE) through the native DF27 scheduler and
// online maintenance runner on a fake clock: ordinary PutObject/DeleteObject, optimize slices when due,
// one maintenance pass per epoch. DF41_PRUNE: native (runner keep-last 2 for every key), trace (the
// trace's own prune ops), none. DF41_SETTLE epochs (default 1). Store in DF41_STORE, receipts to DF41_OUT.
func TestDF41Lane(t *testing.T) {
	root := os.Getenv("DF41_STORE")
	if root == "" {
		t.Skip()
	}
	os.RemoveAll(root)
	f, err := os.Open(os.Getenv("DF41_TRACE"))
	mustOK(t, err)
	type op struct {
		epoch              int
		op, key, fam, name string
	}
	var ops []op
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		c := strings.Split(sc.Text(), "\t")
		if c[0] == "seq" {
			continue
		}
		e, _ := strconv.Atoi(c[1])
		ops = append(ops, op{e, c[2], c[3], c[4], c[5]})
	}
	f.Close()
	out, err := os.OpenFile(os.Getenv("DF41_OUT"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	mustOK(t, err)
	defer out.Close()
	emit := func(m map[string]any) { b, _ := json.Marshal(m); out.Write(append(b, '\n')) }
	lane := os.Getenv("DF41_LANE")
	prune := os.Getenv("DF41_PRUNE")
	settle := 1
	if v, err := strconv.Atoi(os.Getenv("DF41_SETTLE")); err == nil {
		settle = v
	}
	s, err := openStoreWith(root, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	const epoch = time.Hour
	clock := &df27Clock{t: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	pol := defaultServeOptimizePolicy()
	pol.WorkBudget = 256 << 20
	q := newOptSched(pol, time.Duration(settle)*epoch, 3*epoch, 0)
	q.now = clock.now
	q.attach(s)
	q.mu.Lock()
	q.all = nil
	q.mu.Unlock()
	keep := -1
	if prune == "native" {
		keep = 2
	}
	r := &maintRunner{s: s, opt: df20Maint(), keepLast: keep, sched: q}
	slices := 0
	runDue := func() {
		for r.optimizeDue(t.Context()) {
			slices++
		}
	}
	var fg, bg time.Duration
	endEpoch := func(e int) {
		c0 := fb13CPU()
		clock.add(epoch)
		runDue()
		r.pass(t.Context())
		bg += fb13CPU() - c0
		alloc, _, _ := fb13Allocation(t, root)
		emit(map[string]any{"kind": "DF41_EPOCH", "lane": lane, "epoch": e, "alloc": alloc, "slices": slices, "fg_cpu_s": fg.Seconds(), "bg_cpu_s": bg.Seconds()})
	}
	ep := 0
	for _, o := range ops {
		if o.epoch != ep {
			endEpoch(ep)
			ep = o.epoch
		}
		c0 := fb13CPU()
		switch o.op {
		case "put":
			data, err := os.ReadFile(filepath.Join(os.Getenv("DF41_CORPUS"), o.fam, o.name))
			mustOK(t, err)
			_, err = s.PutObject("b", o.key, data, "application/octet-stream", nil)
			mustOK(t, err)
		case "delete":
			mustOK(t, s.DeleteObject("b", o.key))
		case "prune":
			if prune == "trace" {
				k := 2
				res, err := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: o.key, KeepLast: &k})
				if err == nil {
					err = s.ApplyHistoryPrune(&res)
				}
				mustOK(t, err)
			}
		}
		fg += fb13CPU() - c0
	}
	endEpoch(ep)
	// drain: everything still pending is optimized, then a final pass
	for i := 0; i < 4; i++ {
		endEpoch(ep + 1 + i)
	}
	mustOK(t, s.Close())
}
