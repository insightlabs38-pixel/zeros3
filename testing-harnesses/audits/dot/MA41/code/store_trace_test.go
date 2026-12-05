//go:build linux

package main

import (
	"bytes"
	"testing"
)

// Normal explicit constructor on admitted corpora; observe actual request-root
// CAS fetches, not just regenerated plaintext in a memory-only test source.
func TestMA41StoreTrace(t *testing.T) {
	for _, name := range []string{"lua", "zstd-src-fragment"} {
		raw := lr29Load(t, name+".tar.zst")
		l := newAuthLab(t)
		key := name + ".tar.zst"
		l.put(key, raw)
		root, _, e := l.s.repConstructOpt(l.man(key), bytes.NewReader(raw), nil, 0, true, nil, nil, true)
		if e != nil {
			t.Fatal(e)
		}
		sk, ok := seekOf(t, l.s, root).(*zsSeek)
		if !ok {
			t.Fatal("no native seeker")
		}
		for i := 1; i < len(sk.segs)-1; i += max(1, len(sk.segs)/12) {
			sg := sk.segs[i]
			if sg.block < 0 || sg.n < 4096 {
				continue
			}
			for _, width := range []int64{4096, min(65536, sg.n)} {
				var a repReadStats
				var c repCodecTrace
				repSourceObserver = func(rs repReadStats, tr repCodecTrace) {
					a.Chunks += rs.Chunks
					a.LogicalBytes += rs.LogicalBytes
					a.StoredBytes += rs.StoredBytes
					c.add(tr)
				}
				got, e := seekRead(t, l.s, root, sg.off, width)
				repSourceObserver = nil
				if e != nil || !bytes.Equal(got, raw[sg.off:sg.off+width]) {
					t.Fatalf("%s %d/%d exact: %v", name, sg.off, width, e)
				}
				t.Logf("MA41TRACE family=%s offset=%d n=%d chunks=%d physicalPayload=%d logicalComponent=%d plain=%d units=%d rebuilt=%d", name, sg.off, width, a.Chunks, a.StoredBytes, a.LogicalBytes, c.PlainBytes, c.UnitBytes, c.OutBytes)
			}
		}
	}
}
