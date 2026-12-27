package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The group's integration: a capsule's checkpoint member read by grouped consumers (DF216) gives every tensor with the
// digest the capsule records, while the capsule keeps the generation; replicas cost one read of the stored bytes.
func TestDF219GroupCheckpoint(t *testing.T) {
	x := df219New(t, t.TempDir())
	a := x.take(t, "", "")
	p := df219Part(t, a, "ckpt")
	mustOK(t, func() error {
		_, err := x.s.CheckpointSave(x.state.layout(t, x.host, 7), x.ckpt, 0, nil, false, false)
		return err
	}())
	c, err := x.s.CheckpointOpen(p.Tree, p.Generation) // the capsule's generation, no longer the head
	mustOK(t, err)
	defer c.Close()
	cons := []CheckpointConsumer{{Name: "r0", CheckpointRequest: CheckpointRequest{Match: ".*"}}, {Name: "r1", CheckpointRequest: CheckpointRequest{Match: ".*"}}}
	bufs := map[string]*bytes.Buffer{"r0": {}, "r1": {}}
	w := map[string]io.Writer{"r0": bufs["r0"], "r1": bufs["r1"]}
	d, err := c.WriteGroup(cons, 0, w)
	mustOK(t, err)
	want := map[string]string{}
	for _, tn := range p.Checkpoint.Tensors {
		want[tn.Name] = tn.SHA256
	}
	for name, b := range bufs {
		if !bytes.Equal(b.Bytes(), bufs["r0"].Bytes()) {
			t.Fatalf("%s differs from r0", name)
		}
		n := binary.LittleEndian.Uint64(b.Bytes())
		var h map[string]json.RawMessage
		mustOK(t, json.Unmarshal(b.Bytes()[8:8+n], &h))
		got := 0
		for k, v := range h {
			if k == "__metadata__" {
				continue
			}
			var e struct {
				Offsets [2]int64 `json:"data_offsets"`
			}
			mustOK(t, json.Unmarshal(v, &e))
			body := b.Bytes()[8+int64(n):]
			if fmt.Sprintf("%x", sha256.Sum256(body[e.Offsets[0]:e.Offsets[1]])) != want[k] {
				t.Fatalf("%s: tensor %s is not the capsule's", name, k)
			}
			got++
		}
		if got != len(want) {
			t.Fatalf("%s: %d of %d tensors", name, got, len(want))
		}
	}
	if d.Planned <= 0 || d.Demand < 2*d.Planned-d.Planned/10 {
		t.Fatalf("replicas were read twice: demand %d, planned %d", d.Demand, d.Planned)
	}
	if err := x.s.FileTreeDeleteGeneration(p.Tree, p.Generation); err == nil {
		t.Fatal("the capsule's checkpoint was deleted")
	}
}

// The group's integration: a corpus that DF218 built is a capsule's corpus by its root and plan. The capsule keeps the generation
// that the run read against the corpus tree's retention, reads its samples by the corpus' own stream, and a restore proves it.
func TestDF219GroupCorpus(t *testing.T) {
	x := df219New(t, t.TempDir())
	s := x.s
	tree := newUUIDv7()
	b1 := df218Build(t, s, CorpusBuild{Tree: tree, Create: true, Sources: []CorpusSource{{Tree: x.corpus.id, Prefix: "shards"}}})
	seed := int64(11)
	req := CaptureRequest{Version: 1, Series: newUUIDv7(), New: true, Operation: newUUIDv7(), Name: "run",
		Members:    []CaptureMember{{Name: "ckpt", Kind: "tree", ID: x.ckpt}, {Name: "data", Kind: "tree", ID: tree}},
		Experiment: &ExperimentRequest{Roles: []ExperimentRole{{Member: "ckpt", Role: "checkpoint"}, {Member: "data", Role: "corpus", Seed: &seed}}}}
	must2(s.CaptureTake(req, nil))
	a := must2(s.ExperimentAt(req.Series, 1))
	p := df219Part(t, a, "data")
	if p.Corpus.Root != b1.Root || p.Corpus.Samples != b1.Samples || p.Corpus.Plan.Shuffle != "global" || p.Corpus.Plan.Seed != "11" || p.Corpus.Sequence == "" || p.Generation != b1.Generation {
		t.Fatalf("%+v", p.Corpus)
	}
	// the order the capsule names is the corpus' own stream of that plan
	var idx bytes.Buffer
	mustOK(t, s.CorpusStream(context.Background(), CorpusQuery{Tree: tree, Generation: b1.Generation, Plan: *p.Corpus.Plan, Count: -1, Format: "index"}, &idx, nil))
	h := sha256.New()
	for i, l := range strings.Split(strings.TrimSpace(idx.String()), "\n") {
		if i == 0 {
			continue
		}
		var line CorpusIndexLine
		mustOK(t, json.Unmarshal([]byte(l), &line))
		fmt.Fprintf(h, "%s\n", line.ID)
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != p.Corpus.Sequence {
		t.Fatal("the capsule's sequence is not the corpus' plan")
	}
	// the next corpus generation; the capsule keeps the one the run read
	x.shard(t, 9)
	df150Commit(t, x.corpus)
	b2 := df218Build(t, s, CorpusBuild{Tree: tree, Sources: []CorpusSource{{Tree: x.corpus.id, Prefix: "shards"}}})
	if b2.Root == b1.Root {
		t.Fatal("the corpus did not change")
	}
	must2(s.FileTreeRetain(tree, 1))
	if err := s.FileTreeDeleteGeneration(tree, b1.Generation); !errors.Is(err, errVolumeBusy) {
		t.Fatal(err)
	}
	b := must2(s.CaptureTake(CaptureRequest{Version: 1, Series: req.Series, Operation: newUUIDv7()}, nil))
	c := must2(s.ExperimentAt(req.Series, b.Generation))
	d := must2(s.ExperimentCompare(&a.ExperimentRecord, &c.ExperimentRecord))
	for _, m := range d.Members {
		if want := map[string]string{"ckpt": "same", "data": "changed"}[m.Member]; m.Status != want {
			t.Fatalf("%+v", m)
		}
	}
	if v := must2(s.ExperimentShow(req.Series, 1, true)); slices.ContainsFunc(v.Available, func(a ExpAvailable) bool { return !a.Ready }) {
		t.Fatalf("%+v", v.Available)
	}
	out := filepath.Join(t.TempDir(), "run")
	r := must2(s.ExperimentRestore(req.Series, 1, out, false))
	if !r.Recovered {
		t.Fatalf("%+v", r.Parts)
	}
}
