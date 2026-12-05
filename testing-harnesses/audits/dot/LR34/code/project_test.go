package main

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"testing"
)

func lr34Key(i int) [32]byte { return sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(i))) }
func TestLR34ProjectionGuard(t *testing.T) {
	for _, c := range []struct {
		name                 string
		nonroots             int
		wid                  int
		fail, absent, cancel bool
		want                 bool
	}{
		{"empty", 0, 0, false, false, false, true},
		{"healthy", 2, 37, false, false, false, true},
		{"load-limit", 65, 5, false, false, false, false},
		{"size-limit", 2, 16400, false, false, false, false},
		{"missing", 1, 6, false, true, false, false},
		{"read-failed", 1, 6, true, false, false, false},
		{"canceled", 1, 6, false, false, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var ids []string
			roots := map[[32]byte]bool{}
			k := lr34Key(999)
			roots[k] = true
			ids = append(ids, hex.EncodeToString(k[:]))
			for i := range c.nonroots {
				v := lr34Key(i)
				ids = append(ids, hex.EncodeToString(v[:]))
			}
			direct := newDigestTable(2)
			direct.put(lr34Key(12301), 4096)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if c.cancel {
				cancel()
			}
			calls := 0
			load := func(id [32]byte) (*authRecord, error) {
				calls++
				if id == k {
					t.Fatal("direct root was preloaded")
				}
				if c.fail {
					return nil, errors.New("test record unavailable")
				}
				if c.absent {
					return nil, nil
				}
				r := &authRecord{Form: authFormPin}
				r.Pieces = append(r.Pieces, authPiece{SHA: lr34Key(12301), Len: 4096})
				for i := range c.wid {
					r.Pieces = append(r.Pieces, authPiece{SHA: lr34Key(14000 + i), Len: 4096})
				}
				return r, nil
			}
			p, ok := authRebaseProjection(ctx, ids, roots, direct, load)
			if ok != c.want || !ok && p != nil || calls > 64 {
				t.Fatalf("projection ok=%t size=%d loads=%d", ok, len(p), calls)
			}
			if ok && len(p) != c.wid {
				t.Fatalf("projection size %d want %d", len(p), c.wid)
			}
			if ok && len(p) > 0 {
				for i := range c.wid {
					v, yes := p[lr34Key(14000+i)]
					if v != 0 || !yes {
						t.Fatalf("absent or nonzero count at %d", i)
					}
				}
			}
			t.Logf("LR34GUARD name=%s allowed=%t size=%d loads=%d", c.name, ok, len(p), calls)
		})
	}
}
