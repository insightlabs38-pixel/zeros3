package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"testing"
	"time"
)

func TestMA3614PublicLargeVersions(t *testing.T) {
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
	t.Logf("MA3614 exact: %d actual persisted versions compile/reopen in both exact output forms", len(want))
}
