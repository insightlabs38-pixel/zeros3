package main

import (
	"bytes"
	"fmt"
	"sync"
	"testing"
)

type lr14Message struct {
	op       byte
	req, res []byte
}

var lr14Sink int

func lr14CostTranscript(b *testing.B, n int) []lr14Message {
	b.Helper()
	keys := make([]string, 8192)
	for i := range keys {
		keys[i] = fmt.Sprintf("repository/components/types/%04d/packages/source-%06d.go", i%11, i)
	}
	l, r := lr14MakeTarget(keys, n, false)
	var msgs []lr14Message
	var mu sync.Mutex
	makePeer := func(all map[string][32]byte) *projectionPeer {
		rows := make([]projectionRow, 0, len(all))
		for k, sum := range all {
			rows = append(rows, newProjectionRow(lr14Boundary, k, sum))
		}
		tree, e := newProjectionTree(lr14Boundary, rows)
		if e != nil {
			b.Fatal(e)
		}
		e1 := &projectionCacheEntry{tree: tree, token: [16]byte{1, 2, 3}, bucketExists: true}
		return &projectionPeer{boundary: lr14Boundary, exchange: func(op byte, t [16]byte, d []byte) ([]byte, error) {
			out, e := projectionQuery(e1, op, d)
			mu.Lock()
			msgs = append(msgs, lr14Message{op, bytes.Clone(d), bytes.Clone(out)})
			mu.Unlock()
			return out, e
		}}
	}
	p, e := projectionCompare(makePeer(l), makePeer(r), false)
	if len(p.edits) != n || e != nil {
		b.Fatalf("invalid transcript: %v %d", e, len(p.edits))
	}
	return msgs
}
func BenchmarkLR14Codec(b *testing.B) {
	for _, n := range []int{1, 128, 2048} {
		msgs := lr14CostTranscript(b, n)
		for _, name := range []string{"identity", "gzip", "shapes"} {
			b.Run(fmt.Sprintf("%d/%s", n, name), func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					total := 0
					for _, m := range msgs {
						switch name {
						case "identity":
							total += len(m.req) + len(m.res)
						case "gzip":
							total += lr14Gzip(m.req) + lr14Gzip(m.res)
						case "shapes":
							total += lr14ChargeProof(m.op, m.req, m.res, 0, false).combination
						}
					}
					lr14Sink = total
				}
			})
		}
	}
}
