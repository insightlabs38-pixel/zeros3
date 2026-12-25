package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBacklogHistoryCarrierPagedScale668(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() { s.Close() }()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	// Existing native page-backed snapshot root option, distinct from typed carrier index pages.
	if e = s.enableSnapshotPages(); e != nil {
		t.Fatal(e)
	}
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_668_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	bodies := map[[32]byte][]byte{}
	body := func(i int) []byte {
		off := (i * 733) % (len(raw) - 1024)
		b := raw[off : off+1024]
		bodies[sha256.Sum256(b)] = b
		return b
	}
	hot := "scope/hot-深"
	for j := 0; j < 4096; j++ {
		put668(t, s, "b", hot, body(j))
		if j%512 == 72 {
			if e = s.DeleteObject("b", hot); e != nil {
				t.Fatal(e)
			}
		}
		if j == 2047 {
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
		}
	}
	if e = s.DeleteObject("b", hot); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 512; i++ {
		k := fmt.Sprintf("scope/shallow/%06d", i)
		put668(t, s, "b", k, body(5000+i))
		put668(t, s, "b", k, body(6000+i))
	}
	put668(t, s, "b", "scope/é space %", body(8000))
	put668(t, s, "b", "scope-other", body(8001))
	h, c, e := s.ListVersions("b", hot)
	if e != nil || c != nil || len(h) != 4096 {
		t.Fatal("actual history-only hot key", len(h), c, e)
	}
	sourceStore := s.formatSnapshot().StoreID
	id := newUUIDv7()
	summary, e := s.createHistoryCarrier("b", "scope/", id)
	if e != nil || summary.Rows != 5121 || summary.Pages < 10 || summary.SourceStoreID != sourceStore {
		t.Fatal("native scale capture", summary, e)
	}
	frame, e := os.ReadFile(s.snapshotPath(id))
	if e != nil || !bytes.HasPrefix(frame, []byte(snapshotPagesMagic)) {
		t.Fatal("actual native page-backed snapshot root", e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	native, e := s.openHistoryCarrier(id)
	if e != nil {
		t.Fatal(e)
	}
	var maxRows int
	var maxRaw int64
	for _, p := range native.index.pages {
		maxRows = max(maxRows, p.count)
		maxRaw = max(maxRaw, p.raw)
	}
	if maxRows > historyCarrierRows || maxRaw > historyCarrierPageTarget {
		t.Fatal("native bounded typed page", maxRows, maxRaw)
	}
	count := 0
	if e = native.list(func(v historyCarrierRow) error { count++; return native.copyVersion(v, io.Discard) }); e != nil || count != summary.Rows {
		t.Fatal("all native original bodies", count, e)
	}
	if _, e = native.find(hot, ""); e == nil {
		t.Fatal("history-only key incorrectly gains current body")
	}
	for _, i := range []int{0, 1, 511, 512, 1023, 2047, 3071, 4095} {
		want := h[i]
		v, e := native.find(hot, want.versionID)
		if e != nil || v.Sequence != want.seq || v.Entry.ManifestUUID != want.manifestUUID || v.Reason != want.reason || !v.ArchivedAt.Equal(want.archivedAt) {
			t.Fatal("exact high-skew version identity", i, e)
		}
		var b bytes.Buffer
		if e = native.copyVersion(v, &b); e != nil {
			t.Fatal(e)
		}
		ref, ok := bodies[sha256.Sum256(b.Bytes())]
		if !ok || !bytes.Equal(ref, b.Bytes()) {
			t.Fatal("selected original native full body", i)
		}
	}
	native.close()
	file, e := os.Create(filepath.Join(t.TempDir(), "scale.tar"))
	if e != nil {
		t.Fatal(e)
	}
	path := file.Name()
	st, e := writeArchive(s, nil, []archiveRoot{{Kind: "snapshot", ID: id}}, file, archiveOptions{codec: archGzip, workers: 1})
	if e != nil {
		t.Fatal(e)
	}
	if e = file.Close(); e != nil {
		t.Fatal(e)
	}
	v, e := verifyArchives([]string{path})
	if e != nil || len(v) != 1 || v[0].ID != st.ID {
		t.Fatal("native complete archive", e)
	}
	dst := t.TempDir()
	imp, e := importArchiveFiles(dst, []string{path}, nil)
	if e != nil || len(imp.Imported) != 1 {
		t.Fatal(e, imp)
	}
	d, e := OpenStore(dst)
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	r, e := d.openHistoryCarrier(id)
	if e != nil {
		t.Fatal(e)
	}
	if r.index.storeID != sourceStore || d.formatSnapshot().StoreID == sourceStore {
		t.Fatal("captured source provenance")
	}
	count = 0
	if e = r.list(func(v historyCarrierRow) error { count++; return r.copyVersion(v, io.Discard) }); e != nil || count != summary.Rows {
		t.Fatal("imported all original bodies", count, e)
	}
	if v, e := r.find("scope/é space %", ""); e != nil || !v.Current {
		t.Fatal("exact original unicode key", e)
	}
	r.close()
	for _, x := range []*Store{s, d} {
		v, e := x.Verify(true)
		if e != nil || !v.OK() {
			t.Fatal("native deep source/import", e, v.Issues)
		}
	}
	t.Logf("native_paged_scale rows=%d pages=%d max_rows=%d max_raw=%d archive=%d", summary.Rows, summary.Pages, maxRows, maxRaw, st.ArchiveBytes)
}

func TestBacklogHistoryCarrierCutChild668(t *testing.T) {
	if os.Getenv("ZEROS3_HISTORY_CUT_CHILD") != "1" {
		return
	}
	testHook = func(point string) {
		if point == hookBundleSnapshotWritten {
			os.Exit(77)
		}
	}
	_, e := captureHistoryCarrierLocal(os.Getenv("ZEROS3_HISTORY_CUT_DIR"), "b", "p/", os.Getenv("ZEROS3_HISTORY_CUT_ID"))
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(78)
	}
	os.Exit(79)
}

func TestBacklogHistoryCarrierLostReply668(t *testing.T) {
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	old := []byte("complete original source before process cut")
	put668(t, s, "b", "p/key", old)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	id := newUUIDv7()
	cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogHistoryCarrierCutChild668$")
	cmd.Env = append(os.Environ(), "ZEROS3_HISTORY_CUT_CHILD=1", "ZEROS3_HISTORY_CUT_DIR="+dir, "ZEROS3_HISTORY_CUT_ID="+id)
	out, e := cmd.CombinedOutput()
	exit, ok := e.(*exec.ExitError)
	if !ok || exit.ExitCode() != 77 {
		t.Fatal("actual native publication cut", e, string(out))
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.openHistoryCarrier(id)
	if e != nil {
		t.Fatal("visible completed root after real process cut", e)
	}
	original := r.summary()
	r.close()
	put668(t, s, "b", "p/key", []byte("new source after lost reply"))
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	retry, e := captureHistoryCarrierLocal(dir, "b", "p/", id)
	if e != nil || retry.Sequence != original.Sequence || retry.SnapshotID != id || retry.Rows != 1 {
		t.Fatal("scoped durable retry", retry, original, e)
	}
	s, e = OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	r, e = s.openHistoryCarrier(id)
	if e != nil {
		t.Fatal(e)
	}
	defer r.close()
	row, e := r.find("p/key", "")
	if e != nil {
		t.Fatal(e)
	}
	var got bytes.Buffer
	if e = r.copyVersion(row, &got); e != nil || !bytes.Equal(got.Bytes(), old) {
		t.Fatal("cut retry preserved original snapshot", e)
	}
	vr, e := s.Verify(true)
	if e != nil || !vr.OK() {
		t.Fatal("native post-cut deep", e, vr.Issues)
	}
}
