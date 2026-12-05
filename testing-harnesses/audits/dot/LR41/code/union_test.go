package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"testing"
)

func lr41Shape(total int64, bases int, p dwDcoreParams) (nbits, tbits uint) {
	for nbits = uint(p.MinSampleBits); total>>nbits > int64(p.MaxAnchors); nbits++ {
	}
	est := int(total>>nbits) + bases + 64
	for tbits = 4; 1<<tbits < 2*est; tbits++ {
	}
	return
}
func TestLR41UnionShape(t *testing.T) {
	dest := os.Getenv("LR41_UNION_OUT")
	if dest == "" {
		t.Skip("explicit generated union receipt needed")
	}
	var rows []string
	p := dwDcoreDefaultParams()
	lr41Observer = func(event byte, e *rgEval, ids []int32) {
		if event != 'C' {
			return
		}
		g := e.g
		seed := map[[32]byte]bool{}
		if x := g.xidx; x != nil {
			x.mu.Lock()
			for _, h := range x.order {
				seed[h] = true
			}
			x.mu.Unlock()
		}
		for _, v := range ids {
			o := e.opt(v)
			if o.kind != rgDelta || o.win || o.sparse || !o.union {
				continue
			}
			order := o.enc
			if order == nil {
				order = o.bases
			}
			if len(order) < 2 {
				continue
			}
			var total int64
			var keys []byte
			for _, u := range order {
				n := g.nodes[u]
				total += n.size
				keys = append(keys, n.sha[:]...)
			}
			nbits, tbits := lr41Shape(total, len(order), p)
			sh := append(keys, byte(nbits), byte(tbits))
			full := sha256.Sum256(sh)
			head := g.nodes[order[0]]
			hN, hT := lr41Shape(head.size, 1, p)
			prefix := sha256.New()
			prefix.Write(keys[:32])
			prefix.Write([]byte{byte(nbits), byte(tbits)})
			second := sha256.New()
			second.Write(keys[:64])
			second.Write([]byte{byte(nbits), byte(tbits)})
			// Virtual offsets are fixed by ordered exact base identity plus input size.
			var t [8]byte
			binary.LittleEndian.PutUint64(t[:], uint64(head.size))
			prefix.Write(t[:])
			second.Write(t[:])
			rows = append(rows, fmt.Sprintf("%x\t%x\t%x\t%d\t%d\t%d\t%t\t%t", full, prefix.Sum(nil), second.Sum(nil), len(order), 1<<tbits, total, hN == nbits && hT == tbits, seed[head.sha]))
		}
	}
	defer func() { lr41Observer = nil }()
	TestMA65NativePublication(t)
	f, err := os.Create(dest)
	mustOK(t, err)
	for _, s := range rows {
		_, err = fmt.Fprintln(f, s)
		mustOK(t, err)
	}
	mustOK(t, f.Close())
}
