package main

import (
	"crypto/sha256"
	"encoding/hex"
	"reflect"
	"testing"
	"time"
)

func TestMA3268CleanObservedRun(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	mustOK(t, s.CreateBucket("b"))
	_, e = s.PutObject("b", "root", []byte("before"), "application/octet-stream", nil)
	mustOK(t, e)
	entries, e := s.captureSnapshotEntries("b", "")
	mustOK(t, e)
	mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
	_, e = s.PutObject("b", "root", []byte("after"), "application/octet-stream", nil)
	mustOK(t, e)
	id, e := s.CreateMultipartUpload("b", "z", "application/octet-stream", nil)
	mustOK(t, e)
	_, e = s.UploadPart("b", "z", id, 2, []byte("z2"))
	mustOK(t, e)
	_, e = s.UploadPart("b", "z", id, 1, []byte("z1"))
	mustOK(t, e)
	a, e := s.CreateMultipartUpload("b", "a", "application/octet-stream", nil)
	mustOK(t, e)
	_, e = s.UploadPart("b", "a", a, 7, []byte("a7"))
	mustOK(t, e)
	_, e = s.CreateMultipartUpload("b", "empty", "application/octet-stream", nil)
	mustOK(t, e)
	type seen struct {
		scope rootScope
		key   string
		sum   string
	}
	var got []seen
	result, e := s.reachabilityScanOpts(reachOpts{deep: true, dependencies: true, snapRoots: true, obs: func(role rootScope, b, k string, p []chunkRef) {
		for _, c := range p {
			got = append(got, seen{role, b + "/" + k, c.SHA256})
		}
	}})
	mustOK(t, e)
	mk := func(scope rootScope, key, body string) seen {
		h := sha256.Sum256([]byte(body))
		return seen{scope, "b/" + key, hex.EncodeToString(h[:])}
	}
	want := []seen{mk(scopeCurrent, "root", "after"), mk(scopeMultipart, "a", "a7"), mk(scopeMultipart, "z", "z1"), mk(scopeMultipart, "z", "z2"), mk(scopeSnapshot, "root", "before"), mk(scopeHistory, "root", "before")}
	if !result.OK() || result.MultipartRootCount != 3 || !reflect.DeepEqual(got, want) {
		t.Fatalf("observed proof order or bytes changed: %+v\nwant %+v\nissues %+v", got, want, result.Issues)
	}
	page, e := s.ListMultipartUploads("b", "", "", "", "", 100)
	mustOK(t, e)
	if len(page.uploads) != 3 || page.uploads[1].key != "empty" {
		t.Fatal("empty session no longer visible in namespace", page.uploads)
	}
	t.Log("MA3268 exact six observed roots and visible empty session")
}
