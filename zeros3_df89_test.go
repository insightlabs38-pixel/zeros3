package main

// DF89: snapshot catalog memo (scanSnapshotCatalog), snapshot restore pipeline and history prune.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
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
		out[i].Commitment, out[i].Content = df182Digests(t, s, d.SnapshotID)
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
			s.writeSnapCatalogs = false // memos of descriptors; those of catalogs: TestDF182Damage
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
			s.writeSnapCatalogs = false // decodes of descriptors; a catalog is not decoded at all: TestDF182Model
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

// df89RestoreRound is one restore run's observable outcome: the result, each failure, and every
// destination key's exact state with the order in which the run published it.
type df89RestoreRound struct {
	result  string
	fails   []string
	objects []string
}

// df89RestoreRun restores one snapshot into a second store four times with restoreLookahead set to
// width: into an empty destination, again (resume: every entry equivalent), after deleting every
// third destination key and making one key conflict, and after deleting keys again with the
// snapshot deleted once ten entries were acknowledged.
func df89RestoreRun(t *testing.T, width int, paged bool) []df89RestoreRound {
	t.Helper()
	old := restoreLookahead
	restoreLookahead = width
	defer func() { restoreLookahead = old }()
	srcSrv, _, src, closeSrc := newSnapshotTestServer(t, "b")
	defer closeSrc()
	dstSrv, _, dst, closeDst := newSnapshotTestServer(t, "d")
	defer closeDst()
	if paged {
		mustOK(t, srcSrv.store.enableSnapshotPages())
	}
	const n = 30
	for i := range n {
		// Entries five apart share content, so later entries need chunks earlier ones relay.
		body := genRandomBytes(int64(8900+i%5), 3000+(i%5)*40000)
		_, err := srcSrv.store.PutObject("b", fmt.Sprintf("src/k%03d", i), body, "text/x-df89", map[string]string{"i": fmt.Sprint(i)})
		mustOK(t, err)
	}
	snap, err := createSnapshotRemote(src, "b", "src")
	mustOK(t, err)
	dst.Bucket = "d"
	// Hold the destination's first relay or commit until the window's negotiations were sent, so
	// later entries do negotiate chunks that earlier entries relay.
	gate := &df89GateRT{base: dst.HTTPClient.Transport}
	dst.HTTPClient = &http.Client{Transport: gate}
	dkey := func(i int) string { return fmt.Sprintf("out/k%03d", i) }
	var rounds []df89RestoreRound
	for round := range 4 {
		switch round {
		case 2, 3:
			for i := round - 2; i < n; i += 3 {
				mustOK(t, dstSrv.store.DeleteObject("d", dkey(i)))
			}
			if round == 2 {
				_, err := dstSrv.store.PutObject("d", dkey(4), []byte("other"), "text/plain", nil)
				mustOK(t, err)
			}
		}
		var acks int
		withTestHook(t, func(point string) {
			if round == 3 && point == hookAfterAck {
				if acks++; acks == 10 {
					mustOK(t, srcSrv.store.deleteSnapshot(snap.SnapshotID))
				}
			}
		})
		gate.reset(0)
		if round == 0 {
			gate.reset(min(width, n))
		}
		var before uint64
		for i := range n {
			if e, err := dstSrv.store.lookupObject("d", dkey(i)); err == nil && e != nil {
				before = max(before, e.seq)
			}
		}
		res, err := restoreNamespace(restoreNamespaceConfig{Snapshot: src, SnapshotID: snap.SnapshotID, Dest: dst, DestPrefix: "out"})
		mustOK(t, err)
		withTestHook(t, nil)
		r := df89RestoreRound{result: fmt.Sprintf("discovered=%d replicated=%d failed=%d stats=%+v", res.Discovered, res.Replicated, res.Failed, res.Stats)}
		for _, f := range res.Failures {
			msg := strings.NewReplacer(src.Endpoint, "SRC", dst.Endpoint, "DST").Replace(f.Err.Error())
			r.fails = append(r.fails, f.Key+": "+msg)
		}
		var lastSeq uint64
		for i := range n {
			e, m, err := dstSrv.store.HeadObject("d", dkey(i))
			if err != nil {
				r.objects = append(r.objects, dkey(i)+" absent")
				continue
			}
			vs, _, err := dstSrv.store.ListVersions("d", dkey(i))
			mustOK(t, err)
			published := e.seq > before
			if published {
				if e.seq <= lastSeq {
					t.Fatalf("width %d round %d: %s published out of snapshot order", width, round, dkey(i))
				}
				lastSeq = e.seq
			}
			r.objects = append(r.objects, fmt.Sprintf("%s etag=%s size=%d type=%s meta=%v history=%d published=%v",
				dkey(i), e.etag, e.size, e.contentType, m.Metadata, len(vs), published))
		}
		rounds = append(rounds, r)
	}
	return rounds
}

// df89GateRT delays relays and commits until need negotiations were sent (or 300ms passed).
type df89GateRT struct {
	base http.RoundTripper
	mu   sync.Mutex
	need int
	seen int
	open chan struct{}
}

func (g *df89GateRT) reset(need int) {
	g.mu.Lock()
	g.need, g.seen, g.open = need, 0, make(chan struct{})
	if need == 0 {
		close(g.open)
	}
	g.mu.Unlock()
}

func (g *df89GateRT) RoundTrip(r *http.Request) (*http.Response, error) {
	g.mu.Lock()
	open := g.open
	if strings.Contains(r.URL.Path, "negotiate") {
		if g.seen++; g.seen == g.need {
			close(open)
		}
	}
	g.mu.Unlock()
	if strings.HasPrefix(r.URL.Path, zeros3SyncChunksPrefix) || r.URL.Path == zeros3SyncCommitPath {
		select {
		case <-open:
		case <-time.After(300 * time.Millisecond):
		}
	}
	return g.base.RoundTrip(r)
}

// A pipelined namespace restore is observably the sequential one: per-entry outcomes and errors,
// statistics, exact destination bytes, type and metadata, history, and publication in snapshot order,
// over empty, resumed, partial and conflicting destinations and a snapshot deleted mid-run.
func TestDF89RestorePipelineMatchesSequential(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprintf("paged=%v", paged), func(t *testing.T) {
			seq := df89RestoreRun(t, 1, paged)
			if f := seq[3]; len(f.fails) == 0 || !strings.Contains(seq[2].fails[0], "conflict") {
				t.Fatalf("fixture does not exercise conflict and deletion: %+v / %+v", seq[2].fails, f.fails)
			}
			for _, width := range []int{2, 8, 64} {
				got := df89RestoreRun(t, width, paged)
				for r := range seq {
					if got[r].result != seq[r].result || !slices.Equal(got[r].fails, seq[r].fails) || !slices.Equal(got[r].objects, seq[r].objects) {
						t.Fatalf("width %d round %d differs from the sequential restore:\nseq  %s\n     %q\n     %q\ngot  %s\n     %q\n     %q",
							width, r, seq[r].result, seq[r].fails, seq[r].objects, got[r].result, got[r].fails, got[r].objects)
					}
				}
			}
		})
	}
}
