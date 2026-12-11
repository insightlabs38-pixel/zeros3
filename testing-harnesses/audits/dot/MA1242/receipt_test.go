package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"
)

func ma1242ManifestSet(us []packUsage) map[string]bool {
	m := map[string]bool{}
	for _, u := range us {
		if u.LiveManifestRecords > 0 {
			m[u.ID] = true
		}
	}
	return m
}
func TestMA1242BinaryOffloadProof(t *testing.T) {
	g1CDCSpecific(t, "layout")
	for _, n := range []int{16, 512, 1024} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			backend := newDF22Remote(t)
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			inputs := map[string][]byte{}
			names := []string{"curl-8.14.1", "nginx-1.28.0"}
			for _, name := range names {
				body, e := os.ReadFile("../../lr430/inputs/" + name + ".tar.gz")
				mustOK(t, e)
				inputs[name] = body
				_, e = s.PutObject("b", name, body, "application/octet-stream", nil)
				mustOK(t, e)
			}
			if n == 1024 {
				const repeat = 8
				for i := 0; i < repeat; i++ {
					for _, key := range names {
						b := inputs[key]
						_, e = s.PutObject("b", fmt.Sprintf("alias-%d-%s", i, key), b, "application/octet-stream", nil)
						mustOK(t, e)
					}
				}
				entries, e := s.captureSnapshotEntries("b", "")
				mustOK(t, e)
				const sid = "0190a000-0000-7000-8000-000000001185"
				mustOK(t, s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: sid, CreatedAt: time.Unix(1810000000, 0).UTC(), SourceBucket: "b", Entries: entries}))
				_, e = s.PutObject("b", "alias-0-curl-8.14.1", inputs["nginx-1.28.0"], "application/octet-stream", nil)
				mustOK(t, e)
				upload, e := s.CreateMultipartUpload("b", "multipart-fallback", "application/octet-stream", nil)
				mustOK(t, e)
				h, signer := newTestServerAndSignerFor(t, s)
				front := httptest.NewServer(h)
				r := doSignedRequest(t, front.Client(), front.URL, signer, "PUT", "/b/multipart-fallback?partNumber=1&uploadId="+upload, genRandomBytes(1185, 96<<10), nil)
				r.Body.Close()
				front.Close()
				if r.StatusCode != 200 {
					t.Fatal("multipart part upload failed", r.StatusCode)
				}
			}
			s.sealSegments()
			for i := 0; i < n; i++ {
				body := genRandomBytes(int64(118300+i), (3+i%11)<<10)
				k := fmt.Sprintf("small-%04d", i)
				_, e = s.PutObject("b", k, body, "application/octet-stream", nil)
				mustOK(t, e)
				if i%35 == 34 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())
			_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
			mustOK(t, e)
			df22Init(t, root, backend, "ma1242")
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			rr, e := s.computeReachability(false)
			mustOK(t, e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			metadata := ma1242ManifestSet(s.packUsages(rr.live()))
			if len(metadata) == 0 {
				t.Fatal("metadata control not exercised")
			}
			if got := ma1242ManifestSet(s.packUsagesLive(rr.liveSet())); !reflect.DeepEqual(metadata, got) {
				t.Fatal("eligibility differs", metadata, got)
			}
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = false
			opt.BundleBelow = 0
			p, e := s.remoteOffload(opt)
			mustOK(t, e)
			want, e := json.Marshal(p)
			mustOK(t, e)
			if p.Packs < 2 || p.KeptMetadata != len(metadata) {
				t.Fatal("dry plan control", p, len(metadata))
			}
			repeat, e := s.remoteOffload(opt)
			mustOK(t, e)
			repeated, e := json.Marshal(repeat)
			mustOK(t, e)
			if !bytes.Equal(want, repeated) {
				t.Fatal("dry plan not stable")
			}
			opt.Apply = true
			report, e := s.remoteOffload(opt)
			mustOK(t, e)
			if report.Packs != p.Packs || report.KeptMetadata != p.KeptMetadata || report.VerifyBytes != report.ObjectBytes {
				t.Fatalf("applied scope changed %+v", report)
			}
			h, signer := newTestServerAndSignerFor(t, s)
			front := httptest.NewServer(h)
			defer front.Close()
			for _, name := range names {
				body := inputs[name]
				for _, lo := range []int{45, len(body) / 2, len(body) - 4096} {
					r := doSignedRequest(t, front.Client(), front.URL, signer, "GET", "/b/"+name, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, lo+4095)})
					got, e := io.ReadAll(r.Body)
					r.Body.Close()
					mustOK(t, e)
					if r.StatusCode != 206 || !bytes.Equal(got, body[lo:lo+4096]) {
						t.Fatal("signed remote replay changed", name, lo)
					}
				}
			}
			for _, name := range []string{"small-0000", fmt.Sprintf("small-%04d", n-1)} {
				r := doSignedRequest(t, front.Client(), front.URL, signer, "GET", "/b/"+name, nil, nil)
				got, err := io.ReadAll(r.Body)
				r.Body.Close()
				mustOK(t, err)
				var i int
				_, err = fmt.Sscanf(name, "small-%d", &i)
				mustOK(t, err)
				if r.StatusCode != 200 || !bytes.Equal(got, genRandomBytes(int64(118300+i), (3+i%11)<<10)) {
					t.Fatal("retained inline differs", name)
				}
			}
			t.Logf("roots=%d exact_remote_signed=6 exact_inline_signed=2 kept_metadata=%d remote_packs=%d", n, report.KeptMetadata, report.Packs)
			audit, e := s.Verify(true)
			mustOK(t, e)
			if !audit.OK() {
				t.Fatal(audit.Issues)
			}
		})
	}
}
