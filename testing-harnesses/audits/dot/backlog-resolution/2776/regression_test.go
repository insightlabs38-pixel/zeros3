package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type failedWriter2776 struct{ n int64 }

func (w *failedWriter2776) Write(p []byte) (int, error) {
	if w.n > 4096 {
		return 0, errors.New("controlled local writer failure")
	}
	w.n += int64(len(p))
	return len(p), nil
}
func TestBacklogCheckpointDemandCancellation2776(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	src, e := os.ReadFile("/workspace/scratch/59970b1bf780/zs-pythia2736/early-a.safetensors")
	must(e)
	dir := t.TempDir()
	must(os.WriteFile(filepath.Join(dir, "model.safetensors"), src, 0644))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	res, e := s.CheckpointSave(dir, "", 0, nil, false, false)
	must(e)
	c, e := s.CheckpointOpen(res.Root.Tree, 0)
	must(e)
	req := []CheckpointConsumer{{Name: "gone", CheckpointRequest: CheckpointRequest{Match: "."}, Priority: -1}, {Name: "healthy", CheckpointRequest: CheckpointRequest{Match: "."}}, {Name: "replica", CheckpointRequest: CheckpointRequest{Match: "."}, Priority: 1}}
	match, e := ckMatch(".", "")
	must(e)
	box, e := c.Match(match)
	must(e)
	want := sha256.New()
	must(c.WriteSafetensors(want, box, nil))
	for _, budget := range []int64{1 << 20, 64 << 20} {
		var a, b bytes.Buffer
		d, e := c.WriteGroup(req, budget, map[string]io.Writer{"gone": &failedWriter2776{}, "healthy": &a, "replica": &b})
		if e == nil {
			t.Fatal("expected deliberate writer failure")
		}
		for _, v := range []*bytes.Buffer{&a, &b} {
			h := sha256.Sum256(v.Bytes())
			if !bytes.Equal(h[:], want.Sum(nil)) {
				t.Fatal("healthy consumer after writer failure")
			}
		}
		for _, x := range d.Consumers {
			if x.Name == "gone" {
				if x.State != "gone" {
					t.Fatal(x)
				}
			} else if x.State != "done" || x.Size != x.Sent {
				t.Fatal(x)
			}
		}
		t.Logf("actual real checkpoint failed consumer budget=%d planned=%d read=%d reread=%d", budget, d.Planned, d.Read, d.Reread)
	}
	// Cancel while a real native piece waits for a unit, without starting any
	// readers. The same native release/give/demand state then lets a healthy
	// consumer complete; cancellation must not leave duplicate asked entries.
	g, e := c.ckPlan(req[:2], 1<<20)
	must(e)
	defer g.close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var p *ckgPiece
	for i := range g.cons[0].pieces {
		if len(g.cons[0].pieces[i].units) > 0 {
			p = &g.cons[0].pieces[i]
			break
		}
	}
	if p == nil {
		t.Fatal("actual checkpoint has no demand")
	}
	done := make(chan error, 1)
	registered := make(chan struct{})
	go func() {
		g.mu.Lock()
		close(registered)
		e := g.pin(ctx, -1, p)
		g.unpin(p)
		g.give(0)
		g.cons[0].state = ckgGone
		g.mu.Unlock()
		done <- e
	}()
	<-registered
	// g.pin holds mu until it has registered its first demand and waits.
	g.mu.Lock()
	if len(g.askedUnits) != 1 {
		g.mu.Unlock()
		t.Fatal("exact pending request before cancel")
	}
	g.mu.Unlock()
	cancel()
	g.mu.Lock()
	g.cond.Broadcast()
	g.mu.Unlock()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel did not release native wait")
	}
	var healthy bytes.Buffer
	g.mu.Lock()
	g.cons[1].state = ckgReadingOut
	g.mu.Unlock()
	must(g.serve(context.Background(), 1, &healthy, 0))
	got := sha256.Sum256(healthy.Bytes())
	if !bytes.Equal(got[:], want.Sum(nil)) {
		t.Fatal("healthy exact bytes after cancellation")
	}
	g.mu.Lock()
	g.cons[1].state = ckgDone
	for _, i := range g.askedUnits {
		if !g.units[i].asked {
			g.mu.Unlock()
			t.Fatal("stale index entry", i)
		}
	}
	g.mu.Unlock()
	g.close()
	t.Log(fmt.Sprintf("actual canceled registered request and exact later consumer bytes=%d", healthy.Len()))
	must(c.Close())
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
