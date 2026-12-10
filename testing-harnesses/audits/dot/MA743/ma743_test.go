package main

import (
	"strings"
	"testing"
	"time"
)

func TestMA743HistoryVersionIDOwnership(t *testing.T) {
	id := "01234567-89ab-4def-8123-0123456789ab"
	canon := "fedcba98-7654-4cba-8432-0123456789ab"
	tags := []string{id, canon, "legacy archive ID", strings.Repeat("overflow-not-fixed-", 6)}
	want := make([]*historyVersionEntry, 0, len(tags))
	for i, ver := range tags {
		when := time.Unix(int64(128+i), 98765).UTC()
		if i%2 != 0 {
			when = when.In(time.FixedZone("legacy", 60*60))
		}
		want = append(want, &historyVersionEntry{manifestUUID: id, versionID: ver, size: int64(i + 1), etag: strings.Repeat("ab", 16), archivedAt: when, reason: "archive", contentType: "application/test", seq: uint64(i + 1)})
	}
	d := newNSDict(nil)
	payload, e := d.appendHistory(nil, want)
	mustOK(t, e)
	gen := &nsGen{strs: d.strs}
	got, e := gen.decodeHistory(payload)
	mustOK(t, e)
	clear(payload) // only scratch buffer, demonstrates returned strings are owned
	if len(got) != len(want) {
		t.Fatal("version count")
	}
	for i, x := range got {
		y := want[i]
		if x.versionID != y.versionID || x.manifestUUID != y.manifestUUID || x.etag != y.etag || x.size != y.size || x.contentType != y.contentType || x.reason != y.reason || x.seq != y.seq || !x.archivedAt.Equal(y.archivedAt) || x.manifestSHA256 != y.manifestSHA256 {
			t.Fatalf("revision %d mismatched", i)
		}
	}
}
