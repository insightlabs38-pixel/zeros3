package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

var ma1239Mode atomic.Int64

func ma1239CPU() int64 {
	var r syscall.Rusage
	if syscall.Getrusage(syscall.RUSAGE_SELF, &r) != nil {
		return 0
	}
	return int64(r.Utime.Sec+r.Stime.Sec)*1e9 + int64(r.Utime.Usec+r.Stime.Usec)*1000
}
func TestMA1239OldAndDirectMetadata(t *testing.T) {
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
			df22Init(t, root, backend, "ma1239")
			s, e = OpenStore(root)
			mustOK(t, e)
			defer s.Close()
			rr, e := s.computeReachability(false)
			mustOK(t, e)
			if !rr.OK() {
				t.Fatal(rr.Issues)
			}
			metadata := ma1239ManifestPacks(s, &rr, 0)
			if len(metadata) == 0 {
				t.Fatal("metadata control not exercised")
			}
			for _, mode := range []int64{1, 2} {
				if wanted := ma1239ManifestPacks(s, &rr, mode); !reflect.DeepEqual(metadata, wanted) {
					t.Fatal("metadata pack set changed", mode, metadata, wanted)
				}
			}
			t.Logf("fixture=%d metadata=%d manifests=%d chunks=%d", n, len(metadata), rr.manTbl.len(), rr.tbl.len())
			opt := DefaultRemoteOffloadOptions()
			opt.Apply = false
			opt.BundleBelow = 0
			ma1239Mode.Store(0)
			p, e := s.remoteOffload(opt)
			mustOK(t, e)
			want, e := json.Marshal(p)
			mustOK(t, e)
			if p.Packs < 2 {
				t.Fatalf("missing remote dry plan: %+v", p)
			}
			for pair := 0; pair < 5; pair++ {
				for j := range 3 {
					mode := (pair + j) % 3
					ma1239Mode.Store(int64(mode))
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					t0 := ma1239CPU()
					var got RemoteOffloadReport
					for i := 0; i < 8; i++ {
						got, e = s.remoteOffload(opt)
						mustOK(t, e)
					}
					cpu := ma1239CPU() - t0
					runtime.ReadMemStats(&b)
					check, e := json.Marshal(got)
					mustOK(t, e)
					if !bytes.Equal(want, check) {
						t.Fatal("plan report changed", string(want), string(check))
					}
					t.Logf("objects=%d pair=%d mode=%d cpu=%d alloc=%d selected=%d remote_bytes=%d", n, pair, mode, cpu, b.TotalAlloc-a.TotalAlloc, p.Packs, p.ObjectBytes)
				}
			}
			ma1239Mode.Store(2)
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
			audit, e := s.Verify(true)
			mustOK(t, e)
			if !audit.OK() {
				t.Fatal(audit.Issues)
			}
		})
	}
}
