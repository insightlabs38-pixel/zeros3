package main

import "testing"

func TestMA1767AuthorityComponentsMatchTextInventory(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	old, oldT := agWanted, agTargetBytes
	defer func() { agWanted, agTargetBytes = old, oldT }()
	for _, layout := range []string{"legacy", "grouped"} {
		t.Run(layout, func(t *testing.T) {
			agWanted, agTargetBytes = layout == "grouped", 8<<10
			l := b5Family(t)
			defer l.close()
			s := l.s
			reach, e := s.reachabilityScanOpts(reachOpts{dependencies: true})
			mustOK(t, e)
			if !reach.OK() || reach.AuthPins == 0 || reach.AuthDeltas < 2 || reach.directChunks == nil {
				t.Fatal("native dependency fixture incomplete")
			}
			direct := newDigestTable(reach.directChunks.len())
			for i, d := range reach.directChunks.keys {
				direct.put(d, reach.directChunks.lens[i])
			}
			all := newDigestTable(1024)
			for _, name := range reach.AuthLive {
				d, e := decodeHexSHA256(name)
				mustOK(t, e)
				rec, e := s.authLoad(d)
				mustOK(t, e)
				refs, e := s.authRecordChunks(rec)
				mustOK(t, e)
				for _, r := range refs {
					b, e := decodeHexSHA256(r.SHA256)
					mustOK(t, e)
					all.add(b, r.Length)
					if reach.authRoots[rec.SHA] {
						direct.put(b, r.Length)
					}
				}
			}
			var total, depBytes int64
			var depN int
			for i, d := range all.keys {
				n := all.lens[i]
				total += n
				if !direct.has(d) {
					depN++
					depBytes += n
				}
			}
			got, e := s.authorityStorage(reach)
			mustOK(t, e)
			if got.ComponentCount != all.len() || got.ComponentLogical != total || got.DependencyOnly == nil ||
				got.DependencyOnly.Chunks != depN || got.DependencyOnly.ChunkLogical != depBytes {
				t.Fatalf("component or dependency accounting differs: %+v", got)
			}
			if direct.len() != reach.directChunks.len() {
				t.Fatal("direct component set differs")
			}
			for i, d := range direct.keys {
				j := reach.directChunks.find(d)
				if j < 0 || direct.lens[i] != reach.directChunks.lens[j] {
					t.Fatal("exact direct component table differs")
				}
			}
		})
	}
}
