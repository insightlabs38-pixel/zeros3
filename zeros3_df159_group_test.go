package main

// DF156-DF159 together.

import (
	"bytes"
	"os"
	"testing"
)

// TestDF159JoinedPackHeals: a served joined pack whose later references and footer are damaged reads exactly from its set and is
// restored with the same bytes beside the reads; a pack held by the damage is not joined meanwhile.
func TestDF159JoinedPackHeals(t *testing.T) {
	l := newDF159Lab(t, true)
	l.join(t)
	df155Pass(t, l.s)
	pack := l.live()[0].path
	mustOK(t, l.s.Close())
	good := df141Read(t, pack)
	s, h := df157Serve(t, l.dir)
	defer s.Close()
	_, es, err := loadPackFile(pack)
	mustOK(t, err)
	parts := 0
	for i, e := range es {
		if i > 0 && isRefRecord(e.codec) && !isRefRecord(es[i-1].codec) && parts < 2 {
			parts++
			df141Overwrite(t, pack, int64(e.off), make([]byte, 5000))
		}
	}
	df141Overwrite(t, pack, int64(len(good)-60), make([]byte, 60))
	refPageCache.mu.Lock() // decoded pages would hide the damage
	clear(refPageCache.m)
	refPageCache.lru.Init()
	refPageCache.n = 0
	refPageCache.mu.Unlock()
	s.purgeReadCaches()
	b4Check(t, s, l.want)
	st := h.status()
	if parts != 2 || st.Queued != 1 || st.DegradedReads == 0 {
		t.Fatalf("%d parts damaged: %+v", parts, st)
	}
	if st = h.drain(t); !st.Clean || st.PacksRepaired != 1 || !bytes.Equal(df141Read(t, pack), good) {
		t.Fatalf("repair: %+v", st)
	}
	if err := os.Remove(pack); err != nil { // k > m: the parity alone does not bring back a lost file, and says so
		t.Fatal(err)
	}
	s.purgeReadCaches()
	for k := range l.want {
		if _, _, err := s.GetObject("b", k); err == nil {
			continue // held open, or read before
		}
	}
	h.drain(t)
	if st = h.status(); st.Clean || protExists(pack) {
		t.Fatalf("a lost pack beyond its set: %+v", st)
	}
	mustOK(t, os.WriteFile(pack, good, 0o644))
}
