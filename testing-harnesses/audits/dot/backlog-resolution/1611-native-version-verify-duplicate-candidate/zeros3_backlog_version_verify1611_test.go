package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func verify1611OK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Replace one final native split frame in a closed, private fixture. The
// encoder and CRC are the native format; only the archived time changes.
// This simulates a clock rollback, without a production clock hook.
func verify1611Rewrite(t *testing.T, dir string, off int64) {
	t.Helper()
	path := filepath.Join(dir, "journal", "visibility.log")
	raw, err := os.ReadFile(path)
	verify1611OK(t, err)
	n := int(binary.BigEndian.Uint32(raw[off+16 : off+20]))
	if off+int64(journalHeaderSize+n+4) != int64(len(raw)) || raw[off+6] != recordTypePutObjectRootV2 {
		t.Fatal("fixture must end in one native PUT frame")
	}
	payload := raw[off+journalHeaderSize : off+journalHeaderSize+int64(n)]
	var p journalPutPayloadV2
	var digest [32]byte
	compact := journalIsBinPut(payload)
	if compact {
		digest, err = decodeJournalBinPut(payload, &p)
	} else {
		err = json.Unmarshal(payload, &p)
	}
	verify1611OK(t, err)
	if p.Previous == nil {
		t.Fatal("missing predecessor")
	}
	p.Previous.ArchivedAt = time.UnixMilli(versionMinted(p.Previous.ManifestUUID) - 60000).UTC()
	if compact {
		payload = encodeJournalBinPutGen(p, digest, payload[3] == journalBinPut2[3])
		if len(payload) == 0 {
			t.Fatal("native encoded payload")
		}
	} else {
		payload, err = json.Marshal(p)
		verify1611OK(t, err)
	}
	out := append([]byte(nil), raw[:off+journalHeaderSize]...)
	binary.BigEndian.PutUint32(out[off+16:off+20], uint32(len(payload)))
	out = append(out, payload...)
	out = binary.BigEndian.AppendUint32(out, crc32.Checksum(out[off:], castagnoliTable))
	verify1611OK(t, os.WriteFile(path, out, 0600))
	if err := os.Remove(filepath.Join(dir, "journal", journalWatermarkName)); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestBacklogVersionVerify1611(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "split")
	for _, checkpoint := range []bool{false, true} {
		for _, next := range []string{"put"} {
			name := next
			if checkpoint {
				name += "-checkpoint"
			}
			t.Run(name, func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), "s")
				s, err := OpenStore(dir)
				verify1611OK(t, err)
				verify1611OK(t, s.CreateBucket("b"))
				verify1611OK(t, s.KeepVersions("b"))
				one, err := s.PutObject("b", "k", []byte("one"), "", nil)
				verify1611OK(t, err)
				off := s.journal.end.Load()
				two, err := s.PutObject("b", "k", []byte("two"), "", nil)
				verify1611OK(t, err)
				verify1611OK(t, s.Close())
				verify1611Rewrite(t, dir, off)
				s, err = OpenStore(dir)
				verify1611OK(t, err)
				if checkpoint {
					verify1611OK(t, s.nsConsolidate(true))
					verify1611OK(t, s.Close())
					s, err = OpenStore(dir)
					verify1611OK(t, err)
					s.mu.Lock()
					_, _, disk, e := s.histSourceCK(nsKey("b", "k"))
					s.mu.Unlock()
					if e != nil || !disk {
						t.Fatal("expected genuine persisted history", disk, e)
					}
				}
				rows, _, err := s.ListVersions("b", "k")
				verify1611OK(t, err)
				if len(rows) != 1 || rows[0].versionID != one.manifestUUID || rows[0].archivedAt.UnixMilli() >= versionMinted(one.manifestUUID)-10 {
					t.Fatal("native rollback not recovered")
				}
				from := s.journal.end.Load()
				req := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: two.manifestUUID}
				s.submitRootCommit(req)
				verify1611OK(t, req.err)
				path := filepath.Join(dir, "journal", "visibility.log")
				raw, err := os.ReadFile(path)
				verify1611OK(t, err)
				at := from + journalHeaderSize + int64(binary.BigEndian.Uint32(raw[from+16:from+20])) + 4
				if at >= s.journal.end.Load() {
					t.Fatal("not split")
				}
				verify1611OK(t, s.Close())
				verify1611OK(t, os.Truncate(path, at))
				if err := os.Remove(filepath.Join(dir, "journal", journalWatermarkName)); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				s, err = OpenStore(dir)
				verify1611OK(t, err)
				defer s.Close()
				cur, body, err := s.GetObject("b", "k")
				verify1611OK(t, err)
				if cur.manifestUUID != one.manifestUUID || !bytes.Equal(body, []byte("one")) {
					t.Fatal("wrong recovered root")
				}
				// One retained copy plus a reactivated current root is valid
				// immediately after the interrupted split delete.
				r0, err := s.Verify(true)
				verify1611OK(t, err)
				if !r0.OK() {
					t.Fatal("valid partial recovery", r0.Issues)
				}
				_, err = s.PutObject("b", "k", []byte("three"), "", nil)
				verify1611OK(t, err)
				list, _, err := s.listVersions("b", "", "", "", "", 100)
				verify1611OK(t, err)
				seen := 0
				for _, v := range list.items {
					if !v.prefix && v.e.manifestUUID == one.manifestUUID {
						seen++
					}
				}
				if seen != 2 {
					t.Fatal("stock duplicate missing", seen)
				}
				for _, deep := range []bool{false, true} {
					rep, err := s.Verify(deep)
					verify1611OK(t, err)
					found := 0
					for _, issue := range rep.Issues {
						if issue.Kind == "invalid" && issue.Subject == "history:b/k@"+one.manifestUUID && issue.Detail == "duplicate retained visible version ID" {
							found++
						}
					}
					if rep.OK() || found != 1 || rep.Invalid != 1 {
						t.Fatalf("duplicate not detected exactly once: deep=%v %+v", deep, rep.Issues)
					}
				}
				t.Logf("verify1611 checkpoint=%v duplicate retained=%d basic/deep correctly invalid", checkpoint, seen)

			})
		}
	}
}

func TestBacklogVersionVerifyControls1611(t *testing.T) {
	var rows []*historyVersionEntry
	v := &historyVersionEntry{versionID: "same", manifestUUID: "same"}
	hidden := &historyVersionEntry{versionID: "hidden", manifestUUID: "same"}
	rows = append(rows, v, hidden, hidden)
	if duplicateVisibleVersion(rows) != "" {
		t.Fatal("hidden rows alias")
	}
	rows = append(rows, v)
	if duplicateVisibleVersion(rows) != "same" {
		t.Fatal("small duplicate")
	}
	rows = rows[:3]
	for range 100 {
		rows = append(rows, hidden)
	}
	if duplicateVisibleVersion(rows) != "" {
		t.Fatal("large hidden rows alias")
	}
	rows = append(rows, v)
	if duplicateVisibleVersion(rows) != "same" {
		t.Fatal("large duplicate")
	}
}
