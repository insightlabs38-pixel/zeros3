package main

import (
	"reflect"
	"testing"
	"time"
)

func TestAuditRawHistoryLegacyAndSequence(t *testing.T) {
	firstID := "12345678-1234-1234-8234-123456789abc"
	lastID := "12345678-1234-7234-9234-123456789abc"
	records := []*historyVersionEntry{
		{seq: 17, manifestUUID: firstID, versionID: firstID, etag: "a", archivedAt: time.Unix(10, 123).UTC(), reason: "replaced", contentType: "text/plain", size: 1},
		{seq: 29, manifestUUID: "legacy-manifest", versionID: "legacy archived id", etag: "legacy tag", archivedAt: time.Unix(20, 234).In(time.FixedZone("legacy", 3600)), reason: "deleted", contentType: "text/plain", size: 2},
		{seq: 53, manifestUUID: firstID, versionID: lastID, etag: "0123456789abcdef0123456789abcdef", archivedAt: time.Unix(30, 345).UTC(), reason: "replaced", contentType: "text/plain", size: 3},
		{seq: 89, manifestUUID: "legacy-second", versionID: "legacy archived id", etag: "other", archivedAt: time.Unix(40, 456).UTC(), reason: "replaced", contentType: "text/plain", size: 4},
	}
	dict := newNSDict(nil)
	payload, err := dict.appendHistory(nil, records)
	mustOK(t, err)
	gen := nsGen{strs: dict.strs}
	all, err := gen.decodeHistory(payload)
	mustOK(t, err)
	for i := 0; i < 3; i++ {
		v, err := gen.decodeHistoryPoint(payload, records[i].versionID)
		mustOK(t, err)
		if !reflect.DeepEqual(v, all[i]) {
			t.Fatalf("valid row %d differs: got %+v want %+v", i, v, all[i])
		}
	}
	v, err := gen.decodeHistoryPoint(payload, "not-present")
	mustOK(t, err)
	if v != nil {
		t.Fatal("unexpected version match")
	}
	v, err = gen.decodeHistoryPoint(payload, "12345678-1234-1234-8234-123456789ABC")
	mustOK(t, err)
	if v != nil {
		t.Fatal("UUID comparison changed exact identifier equality")
	}
	// Selecting the first row still rejects a trailing byte, exactly like the
	// full decoder. This is an in-memory validation test only.
	extra := append(append([]byte(nil), payload...), 0)
	if v, err := gen.decodeHistoryPoint(extra, firstID); v != nil || err != errNSCorrupt {
		t.Fatalf("point reader did not validate trailing data: %v", err)
	}
	if _, err := gen.decodeHistory(extra); err != errNSCorrupt {
		t.Fatalf("reference trailing data verdict: %v", err)
	}

}

func TestAuditHistoryPointOverlayPrecedence(t *testing.T) {
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	mustOK(t, s.CreateBucket("audit"))
	for _, body := range []string{"first", "second", "live"} {
		_, err := s.PutObject("audit", "x", []byte(body), "text/plain", nil)
		mustOK(t, err)
	}
	mustOK(t, s.nsPublishNow(1))
	s.ns.wg.Wait()
	rows, _, err := s.ListVersions("audit", "x")
	mustOK(t, err)
	if len(rows) != 2 {
		t.Fatalf("expected two durable versions, got %d", len(rows))
	}
	id := rows[0].versionID
	disk, err := s.findHistoryVersion("audit", "x", id)
	mustOK(t, err)
	if !reflect.DeepEqual(disk, rows[0]) {
		t.Fatal("version on disk changed")
	}

	frozen := *disk
	frozen.reason = "frozen"
	mutable := *disk
	mutable.reason = "mutable"
	ck := nsKey("audit", "x")
	s.mu.Lock()
	s.ns.histFrozen = &nsOverlay[[]*historyVersionEntry]{}
	s.ns.histFrozen.set(ck, []*historyVersionEntry{&frozen})
	s.mu.Unlock()
	got, err := s.findHistoryVersion("audit", "x", id)
	mustOK(t, err)
	if got != &frozen {
		t.Fatal("frozen override lost to disk")
	}
	s.mu.Lock()
	s.ns.histMut.set(ck, []*historyVersionEntry{&mutable})
	s.mu.Unlock()
	got, err = s.findHistoryVersion("audit", "x", id)
	mustOK(t, err)
	if got != &mutable {
		t.Fatal("mutable override lost to frozen")
	}
	s.mu.Lock()
	s.ns.histMut.set(ck, nil)
	s.mu.Unlock()
	if got, err = s.findHistoryVersion("audit", "x", id); got != nil || err != errNoSuchVersion {
		t.Fatalf("empty mutable row resurrected history: %v", err)
	}
	if got, err = s.findHistoryVersion("missing", "x", id); got != nil || err != errNoSuchBucket {
		t.Fatalf("missing bucket semantics changed: %v", err)
	}
	s.mu.Lock()
	s.ns.histFrozen = nil
	s.ns.histMut = &nsOverlay[[]*historyVersionEntry]{}
	s.mu.Unlock()
}
