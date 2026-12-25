package main

import (
	"errors"
	"testing"
)

func TestAuditHistorySiblingOwnership(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	mustOK(t, s.nsPublishNow(1))
	s.ns.wg.Wait()
	ck := nsKey("audit", "test")
	old := &historyVersionEntry{manifestUUID: "actual", versionID: "alias", seq: 2}
	newer := &historyVersionEntry{manifestUUID: "newer", versionID: "other", seq: 5}
	s.mu.Lock()
	s.ns.histMut.set(ck, []*historyVersionEntry{old, newer})
	s.mu.Unlock()
	out, _, err := s.ListVersions("audit", "test")
	mustOK(t, err)
	out[0] = nil
	if !s.repManifestLive("audit", "test", "actual") || s.repManifestLive("audit", "test", "alias") {
		t.Fatal("manifest identity conflated with archived version ID")
	}
	s.mu.Lock()
	s.ns.damaged = errNSCorrupt
	s.mu.Unlock()
	if !s.repManifestLive("audit", "test", "absent") {
		t.Fatal("unreadable history must count as live")
	}
	if _, _, err := s.ListVersions("audit", "test"); !errors.Is(err, errNSCorrupt) {
		t.Fatalf("damaged history verdict: %v", err)
	}
	s.mu.Lock()
	s.ns.damaged = nil
	s.ns.histMut = &nsOverlay[[]*historyVersionEntry]{}
	s.mu.Unlock()
}

func TestAuditHistoryPersistedLiveness(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("audit"))
	for _, body := range []string{"original", "intermediate", "current"} {
		_, err = s.PutObject("audit", "versions", []byte(body), "text/plain", nil)
		mustOK(t, err)
	}
	mustOK(t, s.nsPublishNow(1))
	s.ns.wg.Wait()
	s.Close()
	s, err = OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	rows, cur, err := s.ListVersions("audit", "versions")
	mustOK(t, err)
	if len(rows) != 2 || cur == nil || s.ns.gen == nil {
		t.Fatal("expected current and two reopened archived versions")
	}
	for _, id := range []string{rows[0].manifestUUID, rows[1].manifestUUID, cur.manifestUUID} {
		if !s.repManifestLive("audit", "versions", id) {
			t.Fatal("manifest present in the store was reported absent")
		}
	}
	if s.repManifestLive("audit", "versions", "missing") {
		t.Fatal("manifest absent from the store was reported present")
	}
}
