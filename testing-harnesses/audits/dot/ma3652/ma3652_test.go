package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"testing"
	"time"
)

func TestMA3652PublicLargeVersions(t *testing.T) {
	useProductionLayout(t)
	d := t.TempDir()
	s, e := OpenStore(d)
	mustOK(t, e)
	defer func() {
		if s != nil {
			mustOK(t, s.Close())
		}
	}()
	mustOK(t, s.CreateBucket("b"))
	for i := 0; i < 4102; i++ {
		_, e = s.PutObject("b", "k", []byte(fmt.Sprintf("row%d", i)), "text/plain; charset=utf-8", nil)
		mustOK(t, e)
	}
	history, cur, e := s.ListVersions("b", "k")
	mustOK(t, e)
	if cur == nil || len(history) != 4101 {
		t.Fatalf("actual archive rows=%d", len(history))
	}
	want := make([]versionRow, 0, len(history)+1)
	want = append(want, versionRow{VersionID: cur.manifestUUID, Size: cur.size, ETag: cur.etag, ContentType: cur.contentType, Status: "current"})
	for i := len(history) - 1; i >= 0; i-- {
		h := history[i]
		want = append(want, versionRow{VersionID: h.versionID, Size: h.size, ETag: h.etag, ContentType: h.contentType, Timestamp: h.archivedAt.UTC().Format(time.RFC3339Nano), Status: "historical", Deleted: h.reason == historyReasonDeleted})
	}
	mustOK(t, s.Close())
	s = nil
	bin := buildZeros3Binary(t)
	args := []string{"versions", "-store", d, "-bucket", "b", "-key", "k"}
	j, e := exec.Command(bin, append(args, "-json")...).Output()
	mustOK(t, e)
	b, e := json.MarshalIndent(want, "", "  ")
	mustOK(t, e)
	if !bytes.Equal(j, append(b, '\n')) {
		t.Fatalf("compiled CLI JSON differs: got=%d want=%d", len(j), len(b)+1)
	}
	actual, e := exec.Command(bin, args...).Output()
	mustOK(t, e)
	var text bytes.Buffer
	fmt.Fprintf(&text, "%-38s %-12s %10s %-30s %s\n", "VERSION-ID", "STATUS", "SIZE", "TIMESTAMP", "ETAG")
	for _, r := range want {
		status, at := r.Status, r.Timestamp
		if r.Deleted {
			status += "(deleted)"
		}
		if at == "" {
			at = "-"
		}
		fmt.Fprintf(&text, "%-38s %-12s %10d %-30s %s\n", r.VersionID, status, r.Size, at, r.ETag)
	}
	if !bytes.Equal(actual, text.Bytes()) {
		t.Fatal("compiled text CLI differs")
	}
	t.Logf("MA3652 exact: %d actual persisted versions compile/reopen in both exact output forms", len(want))
}

func TestMA3652AllEscapes(t *testing.T) {
	at := time.Unix(1760000000, 731980123).In(time.FixedZone("x", 3600))
	v := &historyVersionEntry{versionID: "id\"<&\x91\u2028", etag: "x\r\n\u0001", contentType: "媒体", archivedAt: at, size: -7, reason: historyReasonDeleted}
	root := &objectEntry{manifestUUID: "value\u2029", etag: "a", contentType: "z"}
	for _, items := range [][]*historyVersionEntry{nil, {v}, {v, v}} {
		for _, cur := range []*objectEntry{nil, root} {
			var rows []versionRow
			if cur != nil {
				rows = append(rows, versionRow{VersionID: cur.manifestUUID, Size: cur.size, ETag: cur.etag, ContentType: cur.contentType, Status: "current"})
			}
			for i := len(items) - 1; i >= 0; i-- {
				e := items[i]
				rows = append(rows, versionRow{VersionID: e.versionID, ETag: e.etag, ContentType: e.contentType, Size: e.size, Timestamp: e.archivedAt.UTC().Format(time.RFC3339Nano), Status: "historical", Deleted: e.reason == historyReasonDeleted})
			}
			reference, e := json.MarshalIndent(rows, "", "  ")
			mustOK(t, e)
			var got bytes.Buffer
			mustOK(t, writeDirectVersionJSON(&got, items, cur))
			if !bytes.Equal(got.Bytes(), append(reference, byte(10))) {
				t.Fatal("direct JSON changed escaping/framing")
			}
		}
	}
	t.Log("MA3652 exact: standard encoder escaping, malformed UTF-8, timestamp precision and empty array convention")
}
