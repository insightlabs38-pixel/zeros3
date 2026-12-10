package main

import (
	"bytes"
	"testing"
)

func TestMA838GitMixedOwnership(t *testing.T) {
	for _, algo := range []repGTAlgo{repGTSHA1, repGTSHA256} {
		for round := 0; round < 3; round++ {
			root := bytes.Repeat([]byte{'r'}, 32)
			delta := func(mark byte) []byte { return []byte{32, 32, 1, mark, 0x90, 31} }
			want := func(prior []byte, mark byte) []byte { return append([]byte{mark}, prior[:31]...) }
			a := want(root, 'a')
			b := want(root, 'b')
			p := want(a, 'p')
			q := want(a, 'q')
			c := want(p, 'c')
			id := func(data []byte) []byte { return repGTObjectID(algo, 3, data) }
			entRoot := repGitTestEntry(3, root, nil)
			entP := repGitTestEntry(repGTrefDelta, delta('p'), id(a))
			entA := repGitTestEntry(repGTofsDelta, delta('a'), repGTencodeOfs(nil, uint64(len(entRoot)+len(entP))))
			entB := repGitTestEntry(repGTofsDelta, delta('b'), repGTencodeOfs(nil, uint64(len(entRoot)+len(entP)+len(entA))))
			entC := repGitTestEntry(repGTrefDelta, delta('c'), id(p))
			entQ := repGitTestEntry(repGTrefDelta, delta('q'), id(a))
			pack := repGitTestPack(algo, 6, entRoot, entP, entA, entB, entC, entQ)
			x, e := repGTParsePackAt(bytes.NewReader(pack), int64(len(pack)), algo, repGTDefaultLimits())
			mustOK(t, e)
			st, e := x.Resolve()
			mustOK(t, e)
			if st.Delta != 5 || st.Full != 1 || st.MaxDepth != 3 {
				t.Fatalf("unexpected valid graph: %+v", st)
			}
			for i, data := range [][]byte{root, p, a, b, c, q} {
				got, e := x.Object(i, nil)
				mustOK(t, e)
				if !bytes.Equal(got, data) || !bytes.Equal(x.Entries[i].ID, id(data)) {
					t.Fatalf("resolved valid mixed object %d changed", i)
				}
			}
		}
	}
}
