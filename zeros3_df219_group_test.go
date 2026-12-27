package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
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
