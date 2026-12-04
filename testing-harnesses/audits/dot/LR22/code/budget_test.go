package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// This is a post-freeze diagnostic, deliberately distinct from the
// scored offline holdout. Both arms use an actual native owner and two
// normal online-maintenance passes; no stock policy override.
func TestLR22OnlineBudget(t *testing.T) {
	p := lr21GitFixture(t, 1, os.Getenv("LR21_CORPUS"))
	base := newRepLab(t, repModePrefer)
	for i, raw := range p {
		base.put(fmt.Sprintf("r%03d", i), raw)
	}
	last := len(p) - 1
	key := fmt.Sprintf("r%03d", last)
	for i := range last {
		k := fmt.Sprintf("r%03d", i)
		if e := base.s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
		delete(base.want, k)
	}
	base.offline(func() {
		zero := 0
		for i := range last {
			if _, e := pruneHistoryStore(base.dir, historyPruneOptions{Bucket: "b", Key: fmt.Sprintf("r%03d", i), KeepLast: &zero}, true); e != nil {
				t.Fatal(e)
			}
		}
	})
	lr22GC(t, base, "budget-base")
	base.close()
	for _, mb := range []int64{1, 8, 16} {
		for _, resect := range []bool{false, true} {
			t.Run(fmt.Sprintf("MiB%d/resection=%t", mb, resect), func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), "clone")
				if err := lr22Clone(base.dir, dir); err != nil {
					t.Fatal(err)
				}
				l := &repLab{t: t, dir: dir, mode: repModePrefer, want: map[string][]byte{key: p[last]}}
				s, e := openStoreWith(dir, true, nsCheckpointDefault(), true)
				if e != nil {
					t.Fatal(e)
				}
				s.setRepMode(l.mode)
				l.s = s
				defer l.close()
				start := lr22Stage(t, l, "online-start")
				_, man := l.manifest(key)
				m, e := scanMerkle(bytes.NewReader(p[last]), int64(len(p[last])))
				if e != nil {
					t.Fatal(e)
				}
				root := lr21ReadRoot(t, l, key, p[last], m).root
				if resect {
					var n int64
					root, n = lr21Resect(t, l.s, man, root)
					t.Logf("LR22ONLINE_RESECTION wireB=%d", n)
					// Publish under single owner before any racing clients. Keep
					// the physical eligibility phase equal: seal new segments.
					l.s.sealSegments()
				}
				opt := defaultMaintOptions()
				opt.MaxRewriteBytes = mb << 20
				opt.Wait = 3 * time.Second
				for pass := 0; pass < 2; pass++ {
					r, e := l.s.maintainOnline(context.Background(), opt)
					if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || r.Deferred != "" || r.Canceled {
						t.Fatalf("maintenance %+v %v", r, e)
					}
					if r.RewriteSourceBytes > opt.MaxRewriteBytes {
						t.Fatal("native source budget exceeded")
					}
					t.Logf("LR22ONLINE pass=%d candidate=%d deferred=%d sourceB=%d deferredB=%d outputB=%d reclaimedPackB=%d totalNetB=%d pending=%d",
						pass, r.CandidatePacks, r.PacksDeferred, r.RewriteSourceBytes, r.DeferredSourceBytes, r.BytesWritten, r.PackBytesReclaimed, r.NetBytesReclaimed, r.PendingPacks)
				}
				l.offline(func() {})
				final := lr22Stage(t, l, "online-reopen")
				t.Logf("LR22ONLINE_DELTA allocationRecoveredB=%d", start-final)
				if end := lr21ReadRoot(t, l, key, p[last], m); end.root.Rep != root.Rep {
					t.Fatal("root lost after bounded maintenance")
				}
				l.exact("budget online re-open")
				lr22Signed(t, l, key)
			})
		}
	}
}
