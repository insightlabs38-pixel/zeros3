package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"hash/crc32"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func clock1610OK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Replace one final native split frame in a closed, private fixture. The
// encoder and CRC are the native format; only the archived time changes.
// This simulates a clock rollback, without a production clock hook.
func clock1610Rewrite(t *testing.T, dir string, off int64) {
	t.Helper()
	path := filepath.Join(dir, "journal", "visibility.log")
	raw, err := os.ReadFile(path)
	clock1610OK(t, err)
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
	clock1610OK(t, err)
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
		clock1610OK(t, err)
	}
	out := append([]byte(nil), raw[:off+journalHeaderSize]...)
	binary.BigEndian.PutUint32(out[off+16:off+20], uint32(len(payload)))
	out = append(out, payload...)
	out = binary.BigEndian.AppendUint32(out, crc32.Checksum(out[off:], castagnoliTable))
	clock1610OK(t, os.WriteFile(path, out, 0600))
	if err := os.Remove(filepath.Join(dir, "journal", journalWatermarkName)); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestBacklogVersionClock1610(t *testing.T) {
	t.Setenv("ZEROS3_PUBLICATION", "split")
	for _, checkpoint := range []bool{false, true} {
		for _, next := range []string{"put", "marker", "delete-current", "group-delete-marker"} {
			name := next
			if checkpoint {
				name += "-checkpoint"
			}
			t.Run(name, func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), "s")
				s, err := OpenStore(dir)
				clock1610OK(t, err)
				clock1610OK(t, s.CreateBucket("b"))
				clock1610OK(t, s.KeepVersions("b"))
				one, err := s.PutObject("b", "k", []byte("one"), "", nil)
				clock1610OK(t, err)
				off := s.journal.end.Load()
				two, err := s.PutObject("b", "k", []byte("two"), "", nil)
				clock1610OK(t, err)
				clock1610OK(t, s.Close())
				clock1610Rewrite(t, dir, off)
				s, err = OpenStore(dir)
				clock1610OK(t, err)
				if checkpoint {
					clock1610OK(t, s.nsConsolidate(true))
					clock1610OK(t, s.Close())
					s, err = OpenStore(dir)
					clock1610OK(t, err)
					s.mu.Lock()
					_, _, disk, e := s.histSourceCK(nsKey("b", "k"))
					s.mu.Unlock()
					if e != nil || !disk {
						t.Fatal("expected genuine persisted history", disk, e)
					}
				}
				rows, _, err := s.ListVersions("b", "k")
				clock1610OK(t, err)
				if len(rows) != 1 || rows[0].versionID != one.manifestUUID || rows[0].archivedAt.UnixMilli() >= versionMinted(one.manifestUUID)-10 {
					t.Fatal("native rollback not recovered")
				}
				from := s.journal.end.Load()
				req := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: two.manifestUUID}
				s.submitRootCommit(req)
				clock1610OK(t, req.err)
				path := filepath.Join(dir, "journal", "visibility.log")
				raw, err := os.ReadFile(path)
				clock1610OK(t, err)
				at := from + journalHeaderSize + int64(binary.BigEndian.Uint32(raw[from+16:from+20])) + 4
				if at >= s.journal.end.Load() {
					t.Fatal("not split")
				}
				clock1610OK(t, s.Close())
				clock1610OK(t, os.Truncate(path, at))
				if err := os.Remove(filepath.Join(dir, "journal", journalWatermarkName)); err != nil && !os.IsNotExist(err) {
					t.Fatal(err)
				}
				s, err = OpenStore(dir)
				clock1610OK(t, err)
				defer s.Close()
				cur, body, err := s.GetObject("b", "k")
				clock1610OK(t, err)
				if cur.manifestUUID != one.manifestUUID || !bytes.Equal(body, []byte("one")) {
					t.Fatal("wrong recovered root")
				}
				switch next {
				case "put":
					_, err = s.PutObject("b", "k", []byte("three"), "", nil)
					clock1610OK(t, err)
				case "marker":
					// Native HTTP pipeline supplies the marker. A normal
					// version delete of the current root is tested separately.
					r := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true}
					s.submitRootCommit(r)
					clock1610OK(t, r.err)
				case "delete-current":
					r := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: one.manifestUUID}
					s.submitRootCommit(r)
					clock1610OK(t, r.err)
				case "group-delete-marker":
					a := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: one.manifestUUID}
					m := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true}
					s.stageMarkers([]*rootCommitReq{m})
					if m.markerErr != nil || m.marker == nil {
						t.Fatal("stage actual marker", m.markerErr)
					}
					z := &rootCommitReq{bucket: "b", key: "k", deleteRoot: true, version: m.marker.manifestUUID}
					s.submitRootCommits([]*rootCommitReq{a, m, z})
					for _, r := range []*rootCommitReq{a, m, z} {
						clock1610OK(t, r.err)
					}
					s.mu.Lock()
					bad := s.versionClockBadKey(nsKey("b", "k"))
					s.mu.Unlock()
					if bad {
						t.Fatal("empty final history retains witness")
					}
				}
				list, _, err := s.listVersions("b", "", "", "", "", 100)
				clock1610OK(t, err)
				seen := 0
				for _, v := range list.items {
					if !v.prefix && v.e.manifestUUID == one.manifestUUID {
						seen++
					}
				}
				want := 1
				if next == "delete-current" || next == "group-delete-marker" {
					want = 0
				}
				if seen != want {
					t.Fatalf("visible old ID %d want %d", seen, want)
				}
				rep, err := s.Verify(true)
				clock1610OK(t, err)
				if !rep.OK() {
					t.Fatal(rep.Issues)
				}
				t.Logf("clock1610 checkpoint=%v next=%s old_ids=%d deep=true", checkpoint, next, seen)
			})
		}
	}
}

func TestBacklogVersionClockWitness1610(t *testing.T) {
	// Healthy 8192-row key, nonmonotone times independent of mint bounds,
	// and a time before mint with no backwards row ordering.
	base := time.UnixMilli(1700000000000)
	rows := make([]*historyVersionEntry, 0, 8192)
	for i := range 8192 {
		ms := base.UnixMilli() + int64(i)*20
		var raw [16]byte
		binary.BigEndian.PutUint64(raw[:8], uint64(ms)<<16|0x7000)
		id := string(nsAppendUUID(nil, raw[:]))
		r := &historyVersionEntry{versionID: id, manifestUUID: id, archivedAt: time.UnixMilli(ms + 5).UTC(), seq: uint64(i + 1)}
		if versionClockBad(rows, r) {
			t.Fatal("healthy history flagged", i)
		}
		rows = append(rows, r)
	}
	var s Store
	for _, r := range rows {
		if s.versionClockBadKey("b\x00healthy") || versionIndex(rows, r.versionID, false) != versionIndex(rows, r.versionID, true) {
			t.Fatal("healthy search mismatch")
		}
	}
	prev := rows[0]
	rollback := *rows[1]
	rollback.archivedAt = prev.archivedAt.Add(-time.Second)
	if !versionClockBad(rows[:1], &rollback) {
		t.Fatal("rollback not detected")
	}
	rollback = *rows[3]
	rollback.archivedAt = rows[3].archivedAt.Add(-time.Minute)
	if !versionClockBad(nil, &rollback) {
		t.Fatal("mint lower bound not detected")
	}
	hidden := *rows[3]
	hidden.versionID = rows[2].versionID
	hidden.archivedAt = base.Add(-time.Minute)
	if versionClockBad(nil, &hidden) || !versionClockBad(rows[:1], &hidden) {
		t.Fatal("hidden row ordering")
	}
	if s.versionClockUnsafe != nil {
		t.Fatal("healthy map allocated")
	}
	t0 := time.Now()
	for range 20000 {
		_ = versionIndex(rows, rows[len(rows)-1].versionID, false)
	}
	t.Logf("clock1610 healthy 8192 rows 20k hinted lookups=%s", time.Since(t0))
	// Actual native packed history decoder vs same decoder plus witness,
	// explicit positive and negative witness, no extra stored metadata.
	d := newNSDict(nil)
	payload, err := d.appendHistory(nil, rows)
	clock1610OK(t, err)
	g := &nsGen{strs: d.strs}
	for _, which := range []bool{false, true, true, false} {
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		t0 := time.Now()
		for range 8 {
			var decoded []*historyVersionEntry
			bad := false
			if which {
				decoded, err = g.decodeHistoryClock(payload, &bad)
			} else {
				decoded, err = g.decodeHistory(payload)
			}
			clock1610OK(t, err)
			if bad || len(decoded) != len(rows) || decoded[8191].versionID != rows[8191].versionID {
				t.Fatal("normal persisted witness")
			}
		}
		runtime.ReadMemStats(&b)
		t.Logf("clock1610 native history decode witness=%v rows=%d elapsed=%s alloc=%d", which, len(rows), time.Since(t0), b.TotalAlloc-a.TotalAlloc)
	}
	altered := *rows[8191]
	altered.archivedAt = rows[8190].archivedAt.Add(-time.Minute)
	rows[8191] = &altered
	payload, err = d.appendHistory(nil, rows)
	clock1610OK(t, err)
	bad := false
	_, err = g.decodeHistoryClock(payload, &bad)
	clock1610OK(t, err)
	if !bad {
		t.Fatal("persisted backwards clock witness missed")
	}

}
