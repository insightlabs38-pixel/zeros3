package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
)

func TestMA749VerifiedCheckpointReach(t *testing.T) {
	root := t.TempDir()
	w, e := openStore(root, true, true)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	const keys, depth = 219, 4
	for rev := 0; rev <= depth; rev++ {
		for i := range keys {
			_, e = w.PutObject("b", fmt.Sprintf("d/shared/long/path/%05d", i), p1cBody(rev*keys+i, 142), "", nil)
			mustOK(t, e)
		}
	}
	w.sealSegments()
	mustOK(t, w.nsConsolidate(true))
	mustOK(t, w.Close())
	var expected []byte
	for _, cp := range []bool{false, true} {
		r, e := openStore(root, false, cp)
		mustOK(t, e)
		if (r.ns.gen != nil) != cp {
			t.Fatal("open selection")
		}
		if cp && r.ns.gen.verifiedHistoryVersions != keys*depth {
			t.Fatalf("checkpoint history count %d", r.ns.gen.verifiedHistoryVersions)
		}
		r.mu.Lock()
		v, release, e := r.nsHistoryView("")
		r.mu.Unlock()
		mustOK(t, e)
		steps, projected, e := r.appendVerifiedCheckpointHistory(v, nil)
		release()
		mustOK(t, e)
		if projected != cp || (cp && len(steps) != keys*depth) || (!cp && len(steps) != 0) {
			t.Fatal("projection eligibility")
		}
		serialize := func(q reachabilityResult) []byte {
			q.materializeChunkMaps()
			if !q.OK() || q.HistoricalRootCount != keys*depth || q.CurrentRootCount != keys {
				t.Fatal("reachability mismatch")
			}
			b, e := json.Marshal(q)
			mustOK(t, e)
			return b
		}
		q, e := r.reachabilityScan(false, nil)
		mustOK(t, e)
		out := serialize(q)
		if !cp {
			expected = out
		} else if !bytes.Equal(out, expected) {
			t.Fatal("native projection evidence differs")
		}
		mustOK(t, r.Close())
	}
}
