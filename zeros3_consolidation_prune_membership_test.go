package main

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

func auditPruneFrame(key string, rows []*historyVersionEntry, n int) journalPruneHistoryPayload {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = rows[i].versionID
	}
	return journalPruneHistoryPayload{Entries: []journalPruneHistoryEntry{{Bucket: "audit", Key: key, VersionIDs: ids}}}
}

func TestAuditPruneRetirementMembership(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		current, shared, zero bool
		drops                 int
	}{
		{"last-reference", false, false, false, 1},
		{"current-reference", true, false, false, 1},
		{"other-archive", false, true, false, 1},
		{"purge-sentinel", false, false, true, 1},
		{"sparse-last", false, false, false, 4},
		{"sparse-current", true, false, false, 4},
		{"sparse-shared", false, true, false, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := OpenStore(t.TempDir())
			mustOK(t, err)
			defer s.Close()
			mustOK(t, s.CreateBucket("audit"))
			rows := make([]*historyVersionEntry, 64)
			for i := range rows {
				id := fmt.Sprint(i)
				rows[i] = &historyVersionEntry{versionID: id, manifestUUID: "id-" + id, manifestSHA256: sha256.Sum256([]byte(id)), seq: uint64(i + 1)}
			}
			if tc.zero {
				rows[0].manifestSHA256 = [32]byte{}
			}
			if tc.shared {
				rows[len(rows)-1].manifestSHA256 = rows[0].manifestSHA256
			}
			ck := nsKey("audit", "versioned")
			s.mu.Lock()
			defer func() {
				s.ns.histMut = &nsOverlay[[]*historyVersionEntry]{}
				s.ns.objMut = &nsOverlay[*objectEntry]{}
				s.mu.Unlock()
			}()
			s.ns.histMut.set(ck, rows)
			if tc.current {
				s.ns.objMut.set(ck, &objectEntry{manifestUUID: rows[0].manifestUUID, manifestSHA256: rows[0].manifestSHA256, seq: 999})
			}
			prep, n, err := s.planHistoryRemoval(auditPruneFrame("versioned", rows, tc.drops))
			mustOK(t, err)
			if n != tc.drops || s.retired.pending != 0 {
				t.Fatalf("pre-journal state changed: removed=%d pending=%d", n, s.retired.pending)
			}
			prep()
			left, ok := s.ns.histMut.find(ck)
			if !ok || len(left) != len(rows)-tc.drops || left[0] != rows[tc.drops] {
				t.Fatal("history survivors changed")
			}
			if s.retired.over != tc.zero {
				t.Fatalf("wholesale=%t want %t", s.retired.over, tc.zero)
			}
			for i := 0; i < tc.drops; i++ {
				want := i > 0 || !tc.current && !tc.shared && !tc.zero
				_, got := s.retired.set[rows[i].manifestSHA256]
				if got != want {
					t.Fatalf("retirement %d=%t want %t", i, got, want)
				}
			}
		})
	}
}
