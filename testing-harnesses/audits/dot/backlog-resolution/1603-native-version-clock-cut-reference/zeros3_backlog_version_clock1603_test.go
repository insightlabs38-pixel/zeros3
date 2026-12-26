package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Test-only clock at the archive timestamp, not process/global system time.
// Native split journal cut exactly as DF196's owner recovery test.
func TestBacklogVersionClock1603(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "split")
	defer func() { versionArchiveClock1603 = 0; versionFullScan1603 = false }()
	for _, full := range []bool{false, true} {
		versionFullScan1603 = full
		dir := filepath.Join(t.TempDir(), "s")
		s, e := OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.CreateBucket("b"); e != nil {
			t.Fatal(e)
		}
		if e = s.KeepVersions("b"); e != nil {
			t.Fatal(e)
		}
		one, e := s.PutObject("b", "k", []byte("one"), "", nil)
		if e != nil {
			t.Fatal(e)
		}
		versionArchiveClock1603 = -time.Minute
		two, e := s.PutObject("b", "k", []byte("two"), "", nil)
		versionArchiveClock1603 = 0
		if e != nil {
			t.Fatal(e)
		}
		rows, _, e := s.ListVersions("b", "k")
		if e != nil || len(rows) != 1 || rows[0].versionID != one.manifestUUID || rows[0].archivedAt.UnixMilli() >= versionMinted(one.manifestUUID)-10 {
			t.Fatal("actual valid archive clock boundary", e)
		}
		from := s.journal.end.Load()
		req := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: two.manifestUUID}
		s.submitRootCommit(req)
		if req.err != nil {
			t.Fatal(req.err)
		}
		logPath := filepath.Join(dir, "journal", "visibility.log")
		raw, e := os.ReadFile(logPath)
		if e != nil {
			t.Fatal(e)
		}
		at := from + journalHeaderSize + int64(binary.BigEndian.Uint32(raw[from+16:from+20])) + 4
		if at >= s.journal.end.Load() {
			t.Fatal("not split two-frame delete")
		}
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		if e = os.Truncate(logPath, at); e != nil {
			t.Fatal(e)
		}
		os.Remove(filepath.Join(dir, "journal", journalWatermarkName))
		s, e = OpenStore(dir)
		if e != nil {
			t.Fatal(e)
		}
		cur, b, e := s.GetObject("b", "k")
		if e != nil || !bytes.Equal(b, []byte("one")) || cur.manifestUUID != one.manifestUUID {
			t.Fatal("actual native recovered first frame", e, string(b))
		}
		rows, _, e = s.ListVersions("b", "k")
		if e != nil || len(rows) < 1 {
			t.Fatal("retained partial row", e)
		}
		if _, e = s.PutObject("b", "k", []byte("three"), "", nil); e != nil {
			t.Fatal("actual concurrent newer PUT after recovery", e)
		}
		rows, _, e = s.ListVersions("b", "k")
		if e != nil {
			t.Fatal(e)
		}
		count := 0
		for _, v := range rows {
			if v.versionID == one.manifestUUID {
				count++
			}
		}
		page, _, e := s.listVersions("b", "", "", "", "", 100)
		if e != nil {
			t.Fatal("native list", e)
		}
		shown := 0
		for _, v := range page.items {
			if !v.prefix && v.e.manifestUUID == one.manifestUUID {
				shown++
			}
		}
		v, verifyErr := s.Verify(true)
		t.Logf("version1603 full_search=%v recovered_old=%s retained_same_id=%d visible_same_id=%d verify_ok=%v verify_error=%v", full, one.manifestUUID, count, shown, v.OK(), verifyErr)
		if !full && (count != 2 || shown != 2) {
			t.Fatal("hypothesis not reproduced", count, shown)
		}
		if full && (count != 1 || shown != 1 || verifyErr != nil || !v.OK()) {
			t.Fatal("full-search independent oracle", count, shown, verifyErr, v.Issues)
		}
		s.Close()
	}
}
