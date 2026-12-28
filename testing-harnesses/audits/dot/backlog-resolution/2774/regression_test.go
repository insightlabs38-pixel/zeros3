package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func stockAsked2774(g *ckGroupState) int {
	best := -1
	for i := range g.units {
		if u := &g.units[i]; u.asked && (u.state == ckgCold || u.state == ckgLet) {
			if best < 0 || u.want < g.units[best].want || u.want == g.units[best].want && u.rank < g.units[best].rank {
				best = i
			}
		}
	}
	if best >= 0 {
		g.units[best].asked = false
	}
	return best
}
func TestBacklogCheckpointAsked2774(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := "/workspace/scratch/59970b1bf780/zs-pythia2736"
	var src [][]byte
	for _, name := range []string{"early-a.safetensors", "early-b.safetensors", "late-a.safetensors", "late-b.safetensors"} {
		raw, e := os.ReadFile(filepath.Join(root, name))
		must(e)
		n := int(binary.LittleEndian.Uint64(raw[:8]))
		if n <= 0 || n+8 >= len(raw) {
			t.Fatal("source header")
		}
		src = append(src, raw[8+n:])
	}
	const count = 4096
	const block = 4096
	head := map[string]any{}
	for i := 0; i < count; i++ {
		head[fmt.Sprintf("t%05d", i)] = map[string]any{"dtype": "F32", "shape": []int{block / 4}, "data_offsets": []int{i * block, (i + 1) * block}}
	}
	h, e := json.Marshal(head)
	must(e)
	for len(h)%8 != 0 {
		h = append(h, ' ')
	}
	host := t.TempDir()
	f, e := os.Create(filepath.Join(host, "model.safetensors"))
	must(e)
	_, e = f.Write(binary.LittleEndian.AppendUint64(nil, uint64(len(h))))
	must(e)
	_, e = f.Write(h)
	must(e)
	for i := 0; i < count; i++ {
		v := src[i%len(src)]
		at := ((i / len(src)) * block) % (len(v) - block)
		_, e = f.Write(v[at : at+block])
		must(e)
	}
	must(f.Close())
	store, e := OpenStore(t.TempDir())
	must(e)
	defer store.Close()
	res, e := store.CheckpointSave(host, "", 0, nil, false, false)
	must(e)
	c, e := store.CheckpointOpen(res.Root.Tree, 0)
	must(e)
	defer c.Close()
	req := []CheckpointConsumer{{Name: "all", CheckpointRequest: CheckpointRequest{Match: "."}}, {Name: "replica", CheckpointRequest: CheckpointRequest{Match: "."}, Priority: 1}, {Name: "partial", CheckpointRequest: CheckpointRequest{Match: "^t00"}, Priority: -1}, {Name: "tail", CheckpointRequest: CheckpointRequest{Match: "^t03"}}}
	plan, e := c.ckPlan(req, 128<<20)
	must(e)
	defer plan.close()
	n := len(plan.units)
	if n < 2048 {
		t.Fatal("actual planned unit count", n)
	}
	t.Logf("actual source-derived checkpoint consumers=%d units=%d demand=%d planned=%d", len(req), n, plan.demand, plan.planned)
	// Both selectors see the exact same actual native unit descriptors. No
	// speculative reading; compare every demand selection/tie and batch-clear.
	for _, width := range []int{1, 4, 16, 64} {
		a, b := &ckGroupState{units: slices.Clone(plan.units)}, &ckGroupState{units: slices.Clone(plan.units)}
		count := 0
		for rep := 0; rep < 128; rep++ {
			var ids []int32
			for j := 0; j < width; j++ {
				i := int32((rep*197 + j*113) % n)
				if slices.Contains(ids, i) {
					continue
				}
				ids = append(ids, i)
				prio := (j+rep)%3 - 1
				a.units[i].asked = true
				a.units[i].want = prio
				b.ask(i, prio)
				if j%3 == 0 {
					a.units[i].want = prio - 2
					b.ask(i, prio-2)
				}
			}
			// Deliberate equal ranks/priorities and one woven-style selected sibling clear.
			if len(ids) > 1 {
				a.units[ids[0]].rank = 0
				a.units[ids[1]].rank = 0
				b.units[ids[0]].rank = 0
				b.units[ids[1]].rank = 0
				a.units[ids[0]].want = -7
				a.units[ids[1]].want = -7
				b.ask(ids[0], -7)
				b.ask(ids[1], -7)
			}
			if len(ids) > 3 {
				a.units[ids[2]].asked = false
				b.clearAsked(int(ids[2]))
				ids = slices.Delete(ids, 2, 3)
			}
			for range ids {
				x, y := stockAsked2774(a), b.pick()
				if x != y || x < 0 {
					t.Fatal("exact priority/tie selection", width, rep, x, y)
				}
				count++
			}
			if len(b.askedUnits) != 0 {
				t.Fatal("pending set leak")
			}
		}
		for _, arm := range []bool{false, true, true, false} {
			x := &ckGroupState{units: slices.Clone(plan.units)}
			at := time.Now()
			used := 0
			for rep := 0; rep < 1024; rep++ {
				for j := 0; j < width; j++ {
					i := int32((rep*197 + j*113) % n)
					if arm {
						x.ask(i, j%3)
					} else {
						x.units[i].asked = true
						x.units[i].want = j % 3
					}
				}
				for j := 0; j < width; j++ {
					var k int
					if arm {
						k = x.pick()
					} else {
						k = stockAsked2774(x)
					}
					if k < 0 {
						t.Fatal("missing selected demand")
					}
					used++
				}
			}
			t.Logf("actual plan units=%d pending=%d candidate=%v picks=%d wall=%s", n, width, arm, used, time.Since(at))
		}
		t.Logf("exact property selections=%d", count)
	}
	// Complete actual native group outputs versus independent ordinary readers.
	want := map[string][32]byte{}
	for _, x := range req {
		match, e := ckMatch(x.Match, x.Format)
		must(e)
		box, e := c.Match(match)
		must(e)
		h := sha256.New()
		must(c.WriteSafetensors(h, box, nil))
		var z [32]byte
		h.Sum(z[:0])
		want[x.Name] = z
	}
	for _, budget := range []int64{1 << 20, 128 << 20} {
		writers := map[string]io.Writer{}
		bufs := map[string]*bytes.Buffer{}
		for _, x := range req {
			bufs[x.Name] = &bytes.Buffer{}
			writers[x.Name] = bufs[x.Name]
		}
		d, e := c.WriteGroup(req, budget, writers)
		must(e)
		if d.Read != d.Planned+d.Reread {
			t.Fatal("native read accounting", d)
		}
		for _, x := range d.Consumers {
			if x.State != "done" || x.Sent != x.Size || sha256.Sum256(bufs[x.Name].Bytes()) != want[x.Name] {
				t.Fatal("exact consumer", x)
			}
		}
		t.Logf("actual native group budget=%d units=%d planned=%d read=%d reread=%d peak=%d", budget, d.Units, d.Planned, d.Read, d.Reread, d.Peak)
	}
	v, e := store.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
