package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestMA1375ConcurrentSignedList(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_PACK_FDS", "16")
	const groups, per = 40, 30
	root := t.TempDir()
	s, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for g := range groups {
		for i := range per {
			id := i*groups + g
			k := fmt.Sprintf("folder/item-%06d", id)
			_, e := s.PutObject("b", k, df72Text(id, 1024), "text/plain", nil)
			mustOK(t, e)
		}
		s.sealSegments()
	}
	mustOK(t, s.Close())
	for _, mode := range []bool{false, true} {
		t.Run(fmt.Sprint("adaptive=", mode), func(t *testing.T) {
			if mode {
				t.Setenv("ZEROS3_PACK_FDS", "16")
			} else {
				t.Setenv("ZEROS3_PACK_FDS", "256")
			}
			dir := t.TempDir()
			copyTreeT(t, root, dir)
			s := b4OpenMaint(t, dir)
			defer s.Close()

			creds := Credentials{AccessKeyID: "AKIAMA1375LOCAL001", SecretAccessKey: "MA1375FixtureOnlyNotARealCredential0123456"}
			signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: "us-east-1"}
			server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
			defer server.Close()
			cli := server.Client()
			read := func() []byte {
				r := doSignedRequest(t, cli, server.URL, signer, http.MethodGet, "/b?list-type=2&max-keys=1000", nil, nil)
				b, e := io.ReadAll(r.Body)
				mustOK(t, e)
				mustOK(t, r.Body.Close())
				if r.StatusCode != http.StatusOK {
					t.Fatal("signed LIST", r.StatusCode)
				}
				return b
			}
			want := read()
			page, e := s.ListObjectsV2("b", "", "", "", 1000)
			mustOK(t, e)
			times, _ := s.listBatchManifestTimes(page, &packHandles{fds: &s.fds})
			if !mode && !s.listManifestScratchUseful(page) {
				t.Fatal("default-cache raw page should use scratch")
			}
			if (times != nil) != mode {
				t.Fatal("unexpected locality gate", mode)
			}
			if !bytes.Contains(want, []byte("<KeyCount>1000</KeyCount>")) {
				t.Fatal("fixture page short")
			}
			oldHook := testHook
			hit := make(chan struct{})
			give := make(chan struct{})
			var release, saw sync.Once
			letGo := func() { release.Do(func() { close(give) }) }
			testHook = func(where string) {
				if where == hookMaintSwapped {
					saw.Do(func() { close(hit); <-give })
				}
			}
			o := defaultMaintOptions()
			o.Wait = 10 * time.Second
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			type result struct {
				report MaintReport
				err    error
			}
			done := make(chan result, 1)
			joined := false
			defer func() {
				letGo()
				cancel()
				if !joined {
					<-done
				}
				testHook = oldHook
			}()
			go func() { r, e := s.maintainOnline(ctx, o); done <- result{r, e} }()
			select {
			case <-hit:
			case r := <-done:
				joined = true
				t.Fatal("maintenance did not reach actual source retirement", r.err, r.report.PacksRetired)
			case <-ctx.Done():
				t.Fatal("maintenance did not reach retirement", ctx.Err())
			}
			for range 3 {
				if !bytes.Equal(read(), want) {
					t.Fatal("changed LIST while repack holds retirement")
				}
			}
			letGo()
			for range 16 {
				if !bytes.Equal(read(), want) {
					t.Fatal("changed LIST during retirement tail")
				}
			}
			resultBack := <-done
			joined = true
			mustOK(t, resultBack.err)
			if resultBack.report.PacksRetired == 0 {
				t.Fatal("no real pack retirement")
			}
			if !bytes.Equal(read(), want) {
				t.Fatal("changed LIST after maintenance")
			}
			s.fds.mu.Lock()
			for _, d := range s.fds.m {
				if d.refs != 0 {
					s.fds.mu.Unlock()
					t.Fatal("borrowed LIST descriptor leaked", d.refs)
				}
			}
			s.fds.mu.Unlock()
			v, e := s.Verify(true)
			mustOK(t, e)
			if !v.OK() {
				t.Fatal("deep verify")
			}
			t.Logf("MA1375 mode=%t retired=%d wrote=%d exact_lists=21", mode, resultBack.report.PacksRetired, resultBack.report.PacksWritten)
		})
	}
}
