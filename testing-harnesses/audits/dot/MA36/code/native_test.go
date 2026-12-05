//go:build linux && amd64

package main

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestMA36ArchiveStream(t *testing.T) {
	dir, name := os.Getenv("MA36_CORPUS"), os.Getenv("MA36_ARCHIVE")
	if dir == "" || name == "" {
		t.Skip("set MA36_CORPUS and MA36_ARCHIVE")
	}
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	var m []lr24File
	if e = json.Unmarshal(raw, &m); e != nil {
		t.Fatal(e)
	}
	hash := ""
	for _, f := range m {
		if f.Name == name {
			hash = f.SHA256
		}
	}
	body, e := os.ReadFile(filepath.Join(dir, name))
	if e != nil || hash == "" || fmt.Sprintf("%x", sha256.Sum256(body)) != hash {
		t.Fatalf("fixture pin %s: %v", name, e)
	}
	const part = 2048
	n := len(body) / part
	if n < 384 {
		t.Fatal("fixture below run geometry")
	}
	l := newRepLab(t, repModeOff)
	var gone []string
	for i := range n {
		key := fmt.Sprintf("gone/k%06d", i)
		if i == 0 {
			key = "gone/anchor/first"
		}
		if i%40 == 11 {
			key = fmt.Sprintf("keep/k%06d", i)
		} else {
			gone = append(gone, key)
		}
		l.put(key, body[i*part:(i+1)*part])
	}
	ent, e := l.s.captureSnapshotEntries("b", "gone/anchor")
	if e != nil || len(ent) != 1 {
		t.Fatalf("snapshot %d %v", len(ent), e)
	}
	id := newUUIDv7()
	if e = l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id, CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: ent}); e != nil {
		t.Fatal(e)
	}
	l.s.sealSegments()
	for _, key := range gone {
		if e = l.s.DeleteObject("b", key); e != nil {
			t.Fatal(e)
		}
		delete(l.want, key)
	}
	l.close()
	zero := 0
	pr, e := pruneHistoryStore(l.dir, historyPruneOptions{Bucket: "b", Prefix: "gone/", KeepLast: &zero}, true)
	if e != nil || pr.VersionsPruned != len(gone) {
		t.Fatalf("prune %d/%d %v", pr.VersionsPruned, len(gone), e)
	}
	df21Resident(t, 400)
	l.s, e = openStoreWith(l.dir, true, nsCheckpointDefault(), true)
	if e != nil {
		t.Fatal(e)
	}
	l.s.setRepMode(repModeOff)
	l.s.locMergeWait()
	if l.s.LocatorStats().Runs == 0 {
		t.Fatal("native persisted runs were not loaded")
	}
	st := l.s.packSnap()
	rs := ma36Runs(t, st)
	label := fmt.Sprintf("case=%s fragments=%d levels=%d", name, n, len(st.levels))
	ma36Exact(t, rs, label)
	if df18Env("MA36_TIMING", 1) != 2 {
		ma36Perf(t, rs, label)
	}

	opt := defaultMaintOptions()
	opt.MaxRewriteBytes = 4 << 20
	opt.Wait = 3 * time.Second
	for j := range 2 {
		r, e := l.s.maintainOnline(context.Background(), opt)
		if e != nil || !r.LiveSetOK || len(r.Issues) != 0 || len(r.Quarantined) != 0 || r.Canceled || r.Deferred != "" || r.RewriteSourceBytes > opt.MaxRewriteBytes {
			t.Fatalf("pass %d: %v, %d issues", j, e, len(r.Issues))
		}
		t.Logf("MA36QUAL pass=%d selected=%d retired=%d sourceB=%d deferredB=%d", j, r.CandidatePacks, r.PacksRetired, r.RewriteSourceBytes, r.DeferredSourceBytes)
	}
	l.offline(func() {})
	lr24Read(t, l, ent[0], body[:part])
	lr24Signed(t, l, gone[0])
	v, e := l.s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatalf("deep verify ended unhealthy: %v", e)
	}
}

// Link the selected engine lane into the same differential analysis.
func (c *runCursor) group() []locRec           { return c.head }
func (c *runCursor) step()                     { c.advance() }
func (c *runCursor) terminal() (uint32, error) { return c.next, c.err }
func (c *runCursor) partial(br *bufio.Reader) {
	c.br = br
	c.next = 0
	c.head = nil
	c.have = false
	c.started = false
	c.err = nil
	c.advance()
}

func init() {
	ma36Lanes = append(ma36Lanes, ma36Lane{"production", func(lv *locRunLevel) ma36Walk { return newRunCursor(lv) }})
}
