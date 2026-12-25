package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func put668(t *testing.T, s *Store, bucket, key string, b []byte) {
	t.Helper()
	done := s.beginOp()
	ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
	if e == nil {
		_, e = s.commitIngested(bucket, key, ing, "application/octet-stream", nil, putCondition{})
	}
	done()
	if e != nil {
		t.Fatal(e)
	}
}
func TestBacklogNativeHistoryCarrier668(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	sourceID := s.formatSnapshot().StoreID
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_668_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	blobs := map[[32]byte][]byte{}
	body := func(i int) []byte {
		off := (i * 919) % (len(raw) - 2048)
		b := raw[off : off+2048]
		blobs[sha256.Sum256(b)] = b
		return b
	}
	var keys []string
	for i := 0; i < 128; i++ {
		k := fmt.Sprintf("scope/%05d", i)
		keys = append(keys, k)
		for j := 0; j < 4; j++ {
			put668(t, s, "b", k, body(i*4+j))
		}
		if i%10 == 0 {
			if e = s.DeleteObject("b", k); e != nil {
				t.Fatal(e)
			}
		}
	}
	hot := "scope/hot"
	keys = append(keys, hot)
	for i := 0; i < 640; i++ {
		put668(t, s, "b", hot, body(2048+i))
		if i%160 == 100 {
			if e = s.DeleteObject("b", hot); e != nil {
				t.Fatal(e)
			}
		}
	}
	put668(t, s, "b", "out-of-scope", body(9000))
	if e = s.nsConsolidate(true); e != nil {
		t.Fatal(e)
	}
	put668(t, s, "b", keys[1], body(9001))
	type id struct{ key, version string }
	want := map[id]historyCarrierRow{}
	for _, k := range keys {
		h, c, e := s.ListVersions("b", k)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range h {
			want[id{k, v.versionID}] = historyCarrierRow{Key: k, Version: v.versionID, Sequence: v.seq, Reason: v.reason, ArchivedAt: v.archivedAt, Entry: historyCarrierEntry("", v.manifestUUID, v.manifestSHA256, v.size, v.etag, v.contentType)}
		}
		if c != nil {
			want[id{k, ""}] = historyCarrierRow{Key: k, Current: true, Sequence: c.seq, Entry: historyCarrierEntry("", c.manifestUUID, c.manifestSHA256, c.size, c.etag, c.contentType)}
		}
	}
	snap := newUUIDv7()
	summary, e := s.createHistoryCarrier("b", "scope/", snap)
	if e != nil || summary.Rows != len(want) || summary.Pages < 3 || summary.SourceStoreID != sourceID {
		t.Fatal("native history capture", summary, e, len(want))
	}
	// Entire capture stays valid across ordinary source mutation and history prune.
	put668(t, s, "b", hot, body(9002))
	keep := 0
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.ApplyHistoryPrune(&pr); e != nil {
		t.Fatal(e)
	}
	retry, e := s.createHistoryCarrier("b", "scope/", snap)
	if e != nil || !reflect.DeepEqual(summary, retry) {
		t.Fatal("same scoped retry", summary, retry, e)
	}
	if _, e = s.createHistoryCarrier("b", "out", snap); e == nil {
		t.Fatal("scope must not silently change")
	}
	check := func(label string, v *Store) {
		r, e := v.openHistoryCarrier(snap)
		if e != nil {
			t.Fatal(label, e)
		}
		defer r.close()
		if !reflect.DeepEqual(summary, r.summary()) {
			t.Fatal(label, "source provenance", r.summary(), summary)
		}
		seen := map[id]bool{}
		e = r.list(func(row historyCarrierRow) error {
			k := id{row.Key, row.Version}
			expected, ok := want[k]
			if !ok || seen[k] {
				return fmt.Errorf("unexpected version %s", row.Key)
			}
			seen[k] = true
			entry := row.Entry
			entry.Key = ""
			if !reflect.DeepEqual(entry, expected.Entry) || row.Sequence != expected.Sequence || row.Current != expected.Current || row.Reason != expected.Reason || !row.ArchivedAt.Equal(expected.ArchivedAt) {
				return fmt.Errorf("exact version metadata %s", row.Key)
			}
			var out bytes.Buffer
			if e := r.copyVersion(row, &out); e != nil {
				return e
			}
			ref, ok := blobs[sha256.Sum256(out.Bytes())]
			if !ok || !bytes.Equal(ref, out.Bytes()) {
				return fmt.Errorf("exact original version bytes %s", row.Key)
			}
			// Query a range of different page ordinals without relying on order of version creation.
			if len(seen)%17 == 0 || row.Key == hot && row.Current {
				found, e := r.find(row.Key, row.Version)
				if e != nil || !reflect.DeepEqual(found, row) {
					return fmt.Errorf("selected typed version query %s %v", row.Key, e)
				}
			}
			return nil
		})
		if e != nil || len(seen) != len(want) {
			t.Fatal(label, "complete typed root", len(seen), len(want), e)
		}
		if _, e = r.find("out-of-scope", ""); e == nil {
			t.Fatal("prefix ignored")
		}
	}
	check("live-store", s)
	carrier, e := s.readSnapshot(snap)
	if e != nil || len(carrier.Entries) != len(want)+1 {
		t.Fatal(e)
	}
	if _, e = s.lookupObject("b", historyCarrierIndexKey); e != errNoSuchKey {
		t.Fatal("no synthetic namespace user object", e)
	}
	path := filepath.Join(t.TempDir(), "history.tar")
	file, e := os.Create(path)
	if e != nil {
		t.Fatal(e)
	}
	st, e := writeArchive(s, nil, []archiveRoot{{Kind: "snapshot", ID: snap}}, file, archiveOptions{codec: archGzip, workers: 1})
	if e != nil {
		t.Fatal(e)
	}
	if e = file.Close(); e != nil {
		t.Fatal(e)
	}
	vr, e := verifyArchives([]string{path})
	if e != nil || len(vr) != 1 || vr[0].ID != st.ID {
		t.Fatal("ordinary native archive verifier", e)
	}
	v, e := openBundles([]string{path}, false)
	if e != nil {
		t.Fatal(e)
	}
	check("portable", v)
	closeBundles(v)
	dest := t.TempDir()
	r, e := importArchiveFiles(dest, []string{path}, nil)
	if e != nil || len(r.Imported) != 1 {
		t.Fatal(e, r)
	}
	v, e = OpenStore(dest)
	if e != nil {
		t.Fatal(e)
	}
	defer v.Close()
	if v.formatSnapshot().StoreID == sourceID {
		t.Fatal("distinct destination identity")
	}
	check("imported", v)
	for _, x := range []*Store{s, v} {
		verify, e := x.Verify(true)
		if e != nil || !verify.OK() {
			t.Fatal("native deep", e, verify.Issues)
		}
	}
	t.Logf("native_history rows=%d pages=%d archive=%d store_id=%s", summary.Rows, summary.Pages, st.ArchiveBytes, summary.SourceStoreID)
}
func TestBacklogHistoryCarrierCLIChild668(t *testing.T) {
	if os.Getenv("ZEROS3_HISTORY_CLI_CHILD") != "1" {
		return
	}
	for i, x := range os.Args {
		if x == "--" {
			runArchive(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
func TestBacklogHistoryCarrierCLI668(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	old, cur := []byte("old exact content"), []byte("new exact content")
	put668(t, s, "b", "p/k", old)
	put668(t, s, "b", "p/k", cur)
	h, _, e := s.ListVersions("b", "p/k")
	if e != nil || len(h) != 1 {
		t.Fatal(e)
	}
	version := h[0].versionID
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	child := func(args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogHistoryCarrierCLIChild668$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZEROS3_HISTORY_CLI_CHILD=1")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		b, e := cmd.Output()
		if e != nil {
			t.Fatal(args, e, stderr.String())
		}
		return b
	}
	id := newUUIDv7()
	path := filepath.Join(t.TempDir(), "out.tar")
	b := child("history-capture", "-store", dir, "-bucket", "b", "-prefix", "p/", "-retry-id", id, "-out", path)
	var summary historyCarrierSummary
	if e = json.Unmarshal(b, &summary); e != nil || summary.SnapshotID != id || summary.Rows != 2 || summary.Archive == nil {
		t.Fatal("native command capture", string(b), e)
	}
	b = child("history-list", "-snapshot", id, path)
	dec := json.NewDecoder(bytes.NewReader(b))
	var listSummary historyCarrierSummary
	if e = dec.Decode(&listSummary); e != nil || listSummary.Rows != 2 || listSummary.Sequence != summary.Sequence {
		t.Fatal(e)
	}
	var got []historyCarrierRow
	for {
		var row historyCarrierRow
		e = dec.Decode(&row)
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		got = append(got, row)
	}
	if len(got) != 2 || !got[0].Current || got[1].Version != version {
		t.Fatal("native CLI typed metadata", got)
	}
	if b = child("history-cat", "-snapshot", id, "-key", "p/k", path); !bytes.Equal(b, cur) {
		t.Fatal("CLI exact current")
	}
	if b = child("history-cat", "-snapshot", id, "-key", "p/k", "-version", version, path); !bytes.Equal(b, old) {
		t.Fatal("CLI exact historical")
	}
	b = child("history-verify", "-snapshot", id, path)
	var verified historyCarrierSummary
	if e = json.Unmarshal(b, &verified); e != nil || verified.SnapshotID != id || verified.Rows != 2 || verified.Sequence != summary.Sequence {
		t.Fatal("CLI complete semantic proof", e)
	}
	b = child("history-capture", "-store", dir, "-bucket", "b", "-prefix", "p/", "-retry-id", id)
	var retry historyCarrierSummary
	if e = json.Unmarshal(b, &retry); e != nil || retry.SnapshotID != id || retry.Sequence != summary.Sequence {
		t.Fatal("CLI retry", e)
	}
}

func TestBacklogEmptyHistoryCarrier668(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	id := newUUIDv7()
	sum, e := s.createHistoryCarrier("b", "absent/", id)
	if e != nil || sum.Rows != 0 || sum.Pages != 0 {
		t.Fatal(sum, e)
	}
	r, e := s.openHistoryCarrier(id)
	if e != nil {
		t.Fatal(e)
	}
	defer r.close()
	count := 0
	if e = r.list(func(historyCarrierRow) error { count++; return nil }); e != nil || count != 0 {
		t.Fatal(e, count)
	}
	if _, e = r.find("absent/k", ""); e == nil {
		t.Fatal("unexpected version")
	}
	v, e := s.Verify(true)
	if e != nil || !v.OK() {
		t.Fatal(e, v.Issues)
	}
}
