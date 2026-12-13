package main

import (
	"crypto/sha256"
	"os"
	"testing"
)

var ma2794LocSink packLoc

func TestMA2794ValueRows(t *testing.T) {
	src := os.Getenv("MA2788_FIXTURE")
	if src == "" {
		t.Skip("pinned native locator fixture only")
	}
	s, e := OpenStoreShared(src)
	mustOK(t, e)
	defer s.Close()
	raw := ma2788Bytes(t)
	st := s.packSnap()
	keys := make([][32]byte, len(raw)/ma2788Piece)
	for i := range keys {
		keys[i] = sha256.Sum256(raw[i*ma2788Piece : (i+1)*ma2788Piece])
		k := keys[i]
		for _, cur := range []*packState{st, st.withoutPacks([]int32{0, 3, 6, 9})} {
			got, ok := cur.primaryReadLoc(&k)
			ws := cur.appendLocs(nil, k)
			if ok != (len(ws) > 0) || ok && got != ws[0] {
				t.Fatal("selected row differs", i, ws, got)
			}
		}
	}
	for i := 0; i < 256; i++ {
		k := sha256.Sum256([]byte{0xff, byte(i)})
		got, ok := st.primaryReadLoc(&k)
		ws := st.appendLocs(nil, k)
		if ok != (len(ws) > 0) || ok && got != ws[0] {
			t.Fatal("miss control differs", i)
		}
	}
	for name, fn := range map[string]func(*[32]byte) (packLoc, bool){
		"pointer": func(k *[32]byte) (packLoc, bool) {
			p := st.best(k)
			if p != nil {
				return p.loc(), true
			}
			return packLoc{}, false
		},
		"value": st.primaryReadLoc,
	} {
		n := testing.AllocsPerRun(40, func() {
			for i := range keys {
				l, ok := fn(&keys[i])
				if !ok {
					panic("native fixture row absent")
				}
				ma2794LocSink = l
			}
		})
		t.Logf("MA2794 result selector=%s keys=%d allocations=%.0f", name, len(keys), n)
	}
}
