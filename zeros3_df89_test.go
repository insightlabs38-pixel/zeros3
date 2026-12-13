package main

// DF89: snapshot catalog memo (scanSnapshotCatalog), snapshot restore pipeline and history prune.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func df89Store(t *testing.T, paged bool) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	t.Cleanup(func() { s.Close() })
	mustOK(t, s.CreateBucket("b"))
	if paged {
		mustOK(t, s.enableSnapshotPages())
	}
	return s, dir
}

func df89Snap(t *testing.T, s *Store, bucket, prefix string) string {
	t.Helper()
	entries, err := s.captureSnapshotEntries(bucket, prefix)
	mustOK(t, err)
	id := newUUIDv7()
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
		CreatedAt: time.Now().UTC(), SourceBucket: bucket, SourcePrefix: prefix, Entries: entries}))
	return id
}

func df89Put(t *testing.T, s *Store, n int, tag string) {
	t.Helper()
	for i := range n {
		_, err := s.PutObject("b", fmt.Sprintf("p/k%04d", i), []byte(fmt.Sprintf("%s-%d", tag, i)), "text/plain", nil)
		mustOK(t, err)
	}
}

// df89Summaries is the oracle: every snapshot decoded in full, summarized.
func df89Summaries(t *testing.T, s *Store) []snapshotSummary {
	t.Helper()
	descs, err := s.listSnapshots()
	mustOK(t, err)
	out := make([]snapshotSummary, len(descs))
	for i, d := range descs {
		out[i] = summarizeSnapshot(d)
	}
	return out
}

func df89SameSummaries(t *testing.T, s *Store) {
	t.Helper()
	got, err := s.listSnapshotSummaries()
	mustOK(t, err)
	want := df89Summaries(t, s)
	if len(got) != len(want) {
		t.Fatalf("summaries %d, oracle %d", len(got), len(want))
	}
	for i := range got {
		if !got[i].CreatedAt.Equal(want[i].CreatedAt) {
			t.Fatalf("created %v vs %v", got[i].CreatedAt, want[i].CreatedAt)
		}
		got[i].CreatedAt, want[i].CreatedAt = time.Time{}, time.Time{}
		if got[i] != want[i] {
			t.Fatalf("summary %d: %+v, oracle %+v", i, got[i], want[i])
		}
	}
}

// A memo answers only for bytes identical to bytes a full decode accepted: damage, replacement by
// another valid descriptor of the same ID, and deletion are each seen exactly as by a full scan.
func TestDF89SnapshotMemoFollowsStoredBytes(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			s, dir := df89Store(t, paged)
			df89Put(t, s, 300, "a")
			a := df89Snap(t, s, "b", "p")
			df89Put(t, s, 40, "b")
			b := df89Snap(t, s, "b", "p")
			df89SameSummaries(t, s) // fills the memos
			if got := s.snapMemoGet(a); got == nil {
				t.Fatal("no memo after a full scan")
			}

			// Damage to the descriptor after its memo was recorded.
			path := s.snapshotPath(a)
			orig, err := os.ReadFile(path)
			mustOK(t, err)
			bad := slices.Clone(orig)
			bad[len(bad)-1] ^= 1
			mustOK(t, os.WriteFile(path, bad, 0o600))
			if _, err := s.listSnapshotSummaries(); err == nil {
				t.Fatal("summaries accepted a damaged descriptor")
			}
			if _, err := s.readSnapshotSummary(a); !errors.Is(err, errSnapshotCorrupt) {
				t.Fatalf("summary of damaged descriptor: %v", err)
			}
			if _, iss := s.scanSnapshotCatalog(func(string) bool { return false }, nil); len(iss) != 1 || iss[0].Kind != "corrupt" {
				t.Fatalf("catalog issues: %+v", iss)
			}
			mustOK(t, os.WriteFile(path, orig, 0o600))
			df89SameSummaries(t, s)

			// Replacement by another valid descriptor carrying the same ID.
			other, err := s.readSnapshot(b)
			mustOK(t, err)
			other.SnapshotID = a
			frame, err := encodeSnapshotDescriptor(other)
			mustOK(t, err)
			if paged {
				frame, err = s.buildSnapshotPages(other, frame)
				mustOK(t, err)
			}
			mustOK(t, os.WriteFile(path, frame, 0o600))
			df89SameSummaries(t, s)
			if sum, err := s.readSnapshotSummary(a); err != nil || sum.ObjectCount != 300 {
				t.Fatalf("replaced summary: %+v %v", sum, err)
			}

			// A descriptor naming another snapshot.
			mustOK(t, os.WriteFile(path, func() []byte { _, f, _ := s.readSnapshotFrame(b); return f }(), 0o600))
			if _, err := s.readSnapshotSummary(a); !errors.Is(err, errSnapshotCorrupt) || !strings.Contains(err.Error(), "file name") {
				t.Fatalf("misnamed descriptor: %v", err)
			}
			mustOK(t, os.WriteFile(path, frame, 0o600))

			// Deletion forgets the memo; a missing file is no snapshot.
			mustOK(t, s.deleteSnapshot(a))
			if s.snapMemoGet(a) != nil {
				t.Fatal("memo survived deletion")
			}
			if _, err := s.readSnapshotSummary(a); !errors.Is(err, errNoSuchSnapshot) {
				t.Fatalf("deleted: %v", err)
			}
			df89SameSummaries(t, s)
			_ = dir
		})
	}
}

// A paged memo re-reads every page: a damaged or missing shared page is an issue, never a missing entry.
func TestDF89SnapshotMemoRereadsPages(t *testing.T) {
	s, dir := df89Store(t, true)
	df89Put(t, s, 400, "a")
	a := df89Snap(t, s, "b", "p")
	df89SameSummaries(t, s)
	m := s.snapMemoGet(a)
	if m == nil || len(m.pages) < 2 {
		t.Fatalf("paged memo: %+v", m)
	}
	page := filepath.Join(dir, snapshotPagesDir, hex.EncodeToString(m.pages[len(m.pages)-1][:]))
	body, err := os.ReadFile(page)
	mustOK(t, err)
	for _, damage := range []func(){
		func() { b := slices.Clone(body); b[len(b)/2] ^= 0x40; mustOK(t, os.WriteFile(page, b, 0o600)) },
		func() { mustOK(t, os.Remove(page)) },
		func() {
			mustOK(t, os.WriteFile(page, append(slices.Clone(body), make([]byte, metaPageLimit)...), 0o600))
		},
	} {
		damage()
		if _, err := s.readSnapshotSummary(a); !errors.Is(err, errSnapshotCorrupt) {
			t.Fatalf("summary over a damaged page: %v", err)
		}
		if _, iss := s.scanSnapshotCatalog(func(string) bool { return false }, nil); len(iss) != 1 {
			t.Fatalf("catalog over a damaged page: %+v", iss)
		}
		mustOK(t, os.WriteFile(page, body, 0o600))
		df89SameSummaries(t, s)
	}
}

// The scheduled graph mark answers known snapshots from their memos and decodes only new ones; every mark
// equals the from-scratch oracle across publish, damage and delete.
func TestDF89GraphMarkUsesMemo(t *testing.T) {
	g1CDCSpecific(t, "cdcbaseline") // the live graph is admitted only without authority bodies (as DF49's tests)
	df49Verify(t)
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			s, _ := df48Store(t)
			defer s.Close()
			if paged {
				mustOK(t, s.enableSnapshotPages())
			}
			df89Put(t, s, 200, "a")
			a := df89Snap(t, s, "b", "p")
			df49Mark(t, s, true)
			df49Mark(t, s, true)
			decodes := 0
			withTestHook(t, func(p string) {
				if p == hookSnapshotCatalogDecode {
					decodes++
				}
			})
			rr, rep := df49Mark(t, s, true)
			if decodes != 0 || rep.GraphMark != "delta" {
				t.Fatalf("a scheduled mark decoded %d known snapshots (%q)", decodes, rep.GraphMark)
			}
			df49Check(t, s, "known", rr)
			df89Put(t, s, 50, "b")
			df89Snap(t, s, "b", "p")
			decodes = 0 // the oracle above decodes in full
			rr, rep = df49Mark(t, s, true)
			if decodes != 1 || rep.GraphMark != "delta" {
				t.Fatalf("a new snapshot was decoded %d times (%q)", decodes, rep.GraphMark)
			}
			df49Check(t, s, "new", rr)
			// Damage to a known snapshot is a snapshot issue for the scheduled mark, as for a full scan.
			path := s.snapshotPath(a)
			orig, err := os.ReadFile(path)
			mustOK(t, err)
			bad := slices.Clone(orig)
			bad[len(bad)/2] ^= 1
			mustOK(t, os.WriteFile(path, bad, 0o600))
			if rr, rep := df49Mark(t, s, true); rr.OK() || !strings.Contains(rep.GraphMark, "snapshot issue") {
				t.Fatalf("damaged snapshot: ok %v mark %q", rr.OK(), rep.GraphMark)
			}
			mustOK(t, os.WriteFile(path, orig, 0o600))
			rr, _ = df49Mark(t, s, true)
			df49Check(t, s, "restored", rr)
			mustOK(t, s.deleteSnapshot(a))
			rr, _ = df49Mark(t, s, true)
			df49Check(t, s, "deleted", rr)
		})
	}
}

func TestDF89HashFileHelpers(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []int{0, 1, 511, 512, 513, 70000} {
		p := filepath.Join(dir, fmt.Sprint(n))
		data := bytes.Repeat([]byte{byte(n)}, n)
		mustOK(t, os.WriteFile(p, data, 0o600))
		got, err := readBoundedFile(p, 1<<20)
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("read %d: %d %v", n, len(got), err)
		}
		if got, err := readBoundedFile(p, 100); err != nil || len(got) != min(n, 101) {
			t.Fatalf("bounded read %d: %d %v", n, len(got), err)
		}
		sum, m, err := hashBoundedFile(p, 1<<20)
		if err != nil || m != int64(n) || sum != sha256.Sum256(data) {
			t.Fatalf("hash %d", n)
		}
		buf := make([]byte, 600)
		h, err := hashFileInto(p, buf)
		if n < 600 && (err != nil || h != sha256.Sum256(data)) || n >= 600 && err == nil {
			t.Fatalf("hashInto %d: %v", n, err)
		}
	}
}
