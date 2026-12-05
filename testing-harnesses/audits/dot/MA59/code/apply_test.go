package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

func TestMA59RefineWarmApply(t *testing.T) {
	type result struct {
		changes []byte
		records [32]byte
		applied int
	}
	once := func(warm bool) result {
		t.Helper()
		l := df32Lab(t)
		p := df24Policy(OptimizePolicy{Profile: "archive", Discovery: "sketch"})
		if warm {
			_, e := l.s.AuthorityOptimize(t.Context(), p)
			mustOK(t, e)
			l.close()
			l.open()
		} else {
			p = df24NoCache(p)
		}
		p.Apply = true
		r, e := l.s.AuthorityOptimize(t.Context(), p)
		mustOK(t, e)
		if r.Applied == 0 || r.Failed != 0 {
			t.Fatalf("apply fixture failed: warm=%t applied=%d failed=%d", warm, r.Applied, r.Failed)
		}
		f, e := l.s.authFiles()
		mustOK(t, e)
		slices.SortFunc(f, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
		h := sha256.New()
		for _, sha := range f {
			a, e := l.s.authLoad(sha)
			mustOK(t, e)
			if a == nil {
				continue
			}
			fmt.Fprintf(h, "%x:%d:%d:%v:%v:%v\n", sha, a.Form, a.Depth, a.Bases, a.Pieces, a.Root)
		}
		l.exact("initial applied")
		l.verifyOK("initial applied")
		l.close()
		l.open()
		l.exact("reopened applied")
		l.verifyOK("reopened applied")
		b, e := json.Marshal(r.Changes)
		mustOK(t, e)
		var sum [32]byte
		copy(sum[:], h.Sum(nil))
		return result{b, sum, r.Applied}
	}
	c, w := once(false), once(true)
	if c.records != w.records || !bytes.Equal(c.changes, w.changes) || c.applied != w.applied {
		t.Fatalf("warmed apply differs: records %x/%x changes %s/%s", c.records, w.records, c.changes, w.changes)
	}
	t.Logf("MA59APPLY applied=%d records=%x changes=%x", c.applied, c.records, sha256.Sum256(c.changes))
}
