//go:build linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"testing"
)

func TestMA3137NativeScrubAccounting(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline")
	for _, bundle := range []bool{false, true} {
		t.Run(fmt.Sprint(bundle), func(t *testing.T) {
			r := newDF22Remote(t)
			dir, bodies := df22Store(t, 12, 1_200_000)
			df22Init(t, dir, r, "ma3137")
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer func() { s.Close() }()
			vers := s.formatSnapshot().StoreFormatVersion
			old, e := scrubSealedPacks(dir, vers, 0, 1, "")
			mustOK(t, e)
			if old.Packs < 2 || old.IssueCount != 0 {
				t.Fatal("fixture missing multiple checked packs", old.Packs, old.IssueCount)
			}
			files, e := listPackInventory(dir, vers)
			mustOK(t, e)
			info, e := os.Stat(files[0].path)
			mustOK(t, e)
			first := info.Size()
			op := DefaultRemoteOffloadOptions()
			op.Apply = true
			if bundle {
				op.BundleBelow, op.BundleTarget = 2<<20, 5<<20
			} else {
				op.BundleBelow, op.BundleTarget = 0, 0
			}
			off, e := s.remoteOffload(op)
			mustOK(t, e)
			if off.Packs == 0 || bundle && off.Bundles == 0 || !bundle && off.Bundles != 0 {
				t.Fatal("unexercised cold offload variant", off.Packs, off.Bundles)
			}
			rs, e := remoteStoreFor(dir)
			mustOK(t, e)
			start := rs.snapshot()
			none, e := scrubSealedPacks(dir, vers, first-1, 1, "")
			mustOK(t, e)
			noIO := remoteStatsDelta(rs.snapshot(), start)
			if none.AssignedBytes != 0 || none.Packs != 0 || none.NextBytes != first || noIO.Gets != 0 {
				t.Fatal("empty assignment was not empty")
			}
			start = rs.snapshot()
			one, e := scrubSealedPacks(dir, vers, first, 1, "")
			mustOK(t, e)
			tail, e := scrubSealedPacks(dir, vers, 0, 2, one.Last)
			mustOK(t, e)
			reads := remoteStatsDelta(rs.snapshot(), start)
			now, e := scrubSealedPacks(dir, vers, 0, 1, "")
			mustOK(t, e)
			if !reflect.DeepEqual(old, now) || one.Packs != 1 || tail.Last != old.Last || one.Next == "" ||
				one.AssignedBytes+tail.AssignedBytes != old.AssignedBytes ||
				one.IndexedRecords+tail.IndexedRecords != old.IndexedRecords ||
				one.IssueCount+tail.IssueCount != 0 || reads.Gets == 0 {
				t.Fatal("native physical or resume reports changed")
			}
			var local int64
			for _, f := range files {
				st, e := os.Stat(f.path)
				mustOK(t, e)
				local += st.Sys().(*syscall.Stat_t).Blocks * 512
				if filepath.Ext(f.path) != ".pack" {
					t.Fatal("wrong inventory member")
				}
			}
			if local >= old.AssignedBytes {
				t.Fatal("fixture failed to prove sparse block allocation")
			}
			mustOK(t, s.Close())
			s, e = OpenStore(dir)
			mustOK(t, e)
			df22ReadAll(t, s, bodies)
			t.Logf("MA3137_LANE bundled=%v packs=%d bundled_objects=%d assigned=%d allocated_pack_blocks_bytes=%d fetched=%d gets=%d exact_objects=%d",
				bundle, old.Packs, off.Bundles, old.AssignedBytes, local, reads.GetBytes, reads.Gets, len(bodies))
		})
	}
	t.Log("MA3137 exact scrub and reopen lanes=2")
}
