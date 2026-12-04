package main

import (
	"bytes"
	"fmt"
	"os"
	"testing"
	"time"
)

// The same section can own children needed by more than one retained root.
// Keep an old, non-current revision solely via a normal snapshot while exact
// resection replaces the latest root; native prune/GC/repack must retain both.
func TestLR22SnapshotOwner(t *testing.T) {
	p := lr21GitFixture(t, 1, os.Getenv("LR21_CORPUS"))
	l := newRepLab(t, repModePrefer)
	keyFor := func(i int) string {
		if i == 7 {
			return "r007/old"
		}
		return fmt.Sprintf("r%03d", i)
	}
	for i, raw := range p {
		l.put(keyFor(i), raw)
	}
	last := len(p) - 1
	key := fmt.Sprintf("r%03d", last)
	oldKey := keyFor(7)
	ent, e := l.s.captureSnapshotEntries("b", "r007")
	if e != nil || len(ent) != 1 {
		t.Fatalf("capture snapshot: %d %v", len(ent), e)
	}
	if ent[0].Key != oldKey {
		t.Fatalf("unexpected snapshot key %s", ent[0].Key)
	}
	snap := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ent}
	if e = l.s.publishSnapshot(snap); e != nil {
		t.Fatal(e)
	}
	for i := range last {
		k := keyFor(i)
		if e = l.s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
		delete(l.want, k)
	}
	l.offline(func() {
		zero := 0
		for i := range last {
			if _, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Key: keyFor(i), KeepLast: &zero}, true); e != nil {
				t.Fatal(e)
			}
		}
	})
	lr22GC(t, l, "snapshot-retained")
	_, man := l.manifest(key)
	m, e := scanMerkle(bytes.NewReader(p[last]), int64(len(p[last])))
	if e != nil {
		t.Fatal(e)
	}
	before := lr21ReadRoot(t, l, key, p[last], m).root
	pin := ent[0].ManifestUUID
	if !repHasRoot(l.s, pin) {
		t.Fatal("old root is not retained: invalid test")
	}
	oldPhysical := repPhysicalOf(t, l.s, pin)
	currentPhysical := repPhysicalOf(t, l.s, before.ManifestUUID)
	shared := 0
	for digest := range oldPhysical {
		if _, ok := currentPhysical[digest]; ok {
			shared++
		}
	}
	if shared == 0 {
		t.Fatal("snapshot has no shared representation records: invalid test")
	}
	after, n := lr21Resect(t, l.s, man, before)
	if after.Rep == before.Rep {
		t.Fatal("expected new root")
	}
	lr22GC(t, l, "snapshot-after-resection")
	l.offline(func() {
		r, e := repackStore(l.dir, repackOptions{MaxLivePercent: 100, TargetBytes: defaultPackTargetBytes, Compress: true})
		if e != nil || !r.LiveSetOK || len(r.Quarantined) != 0 {
			t.Fatalf("repack %+v %v", r, e)
		}
	})
	desc, e := l.s.readSnapshot(snap.SnapshotID)
	if e != nil || len(desc.Entries) != 1 || desc.Entries[0].ManifestUUID != pin {
		t.Fatalf("snapshot identity changed: %+v %v", desc, e)
	}
	wantSum, e := decodeHexSHA256(desc.Entries[0].ManifestSHA256)
	if e != nil {
		t.Fatal(e)
	}
	oldMan, e := l.s.readVerifiedManifest(pin, wantSum)
	if e != nil {
		t.Fatal(e)
	}
	if got := repReadAll(t, l.s, oldMan, byteRange{0, int64(len(p[7]) - 1)}); !bytes.Equal(got, p[7]) {
		t.Fatal("snapshot-only replay changed after resection/GC/repack")
	}
	if got := l.exact("current and snapshot"); got.RepresentationsVerified != 2 {
		t.Fatalf("deep verified %d roots, expected exactly two", got.RepresentationsVerified)
	}
	lr22Signed(t, l, key)
	t.Logf("LR22SNAPSHOT sharedRecordIDs=%d pinnedRecordIDs=%d componentWriteB=%d", shared, len(oldPhysical), n)
}
