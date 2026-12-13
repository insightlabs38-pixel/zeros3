package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestMA2596LegacyAmbiguousDirectoryCommit(t *testing.T) {
	files := map[string][]byte{"a": genRandomBytes(259601, 170000), "b": genRandomBytes(259602, 190000)}
	root := t.TempDir()
	writeDirSyncTree(t, root, files)
	for _, keepVersion := range []bool{false, true} {
		for _, forward := range []bool{false, true} {
			p := newDF86Peer(t, "b")
			for k, b := range files {
				_, e := p.srv.store.PutObject("b", k, b, "application/octet-stream", nil)
				mustOK(t, e)
			}
			var dropped atomic.Bool
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				switch r.URL.Path {
				case zeros3SyncInfoPath:
					old := httptest.NewRecorder()
					p.srv.ServeHTTP(old, r)
					if old.Code != http.StatusOK {
						t.Error("legacy discovery", old.Code)
					}
					body := old.Body.Bytes()
					if !keepVersion {
						body = bytes.Replace(body, []byte(`,"commit_expected_version":true`), nil, 1)
					}
					body = bytes.Replace(body, []byte(`,"commit_expected_publication":true`), nil, 1)
					if len(body) == old.Body.Len() {
						t.Error("capability not actually suppressed")
					}
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(old.Code)
					_, _ = w.Write(body)
					return true
				case nativeBatchCommit:
					if dropped.Swap(true) {
						return false
					}
					if forward {
						rec := httptest.NewRecorder()
						p.srv.ServeHTTP(rec, r)
						if rec.Code != http.StatusOK {
							t.Error("batch was not executed", rec.Code)
						}
					}
					panic(http.ErrAbortHandler)
				}
				return false
			}
			r, e := syncDirectory(root, "b", "", p.cfg())
			mustOK(t, e)
			if !dropped.Load() || r.OK() != forward || p.count(http.MethodPost+" "+zeros3SyncCommitPath) != 0 {
				t.Fatalf("forward=%t unexpectedly replayed a legacy existing write: %+v", forward, r)
			}
			for k, b := range files {
				n := 1
				if forward {
					n++
				}
				if df88VersionCount(t, p, "b", k) != n || !bytes.Equal(getSyncObjectBytes(t, p.ts, p.creds, p.region, "b", k), b) {
					t.Fatal("legacy versions or bytes changed", k, n)
				}
			}
		}
	}
}
func TestMA2596DirectorySameETagDifferentMetadata(t *testing.T) {
	a := genRandomBytes(259603, 170000)
	b := genRandomBytes(259604, 190000)
	root := t.TempDir()
	writeDirSyncTree(t, root, map[string][]byte{"a": a, "b": b})
	p := newDF86Peer(t, "b")
	for k, d := range map[string][]byte{"a": a, "b": b} {
		_, e := p.srv.store.PutObject("b", k, d, "application/octet-stream", nil)
		mustOK(t, e)
	}
	var raced atomic.Bool
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != nativeBatchCommit || raced.Swap(true) {
			return false
		}
		if _, e := p.srv.store.PutObject("b", "a", a, "application/octet-stream", map[string]string{"writer": "other"}); e != nil {
			t.Error(e)
		}
		return false
	}
	res, e := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, e)
	if !raced.Load() || res.Synced != 1 || res.Failed != 1 || df88VersionCount(t, p, "b", "a") != 2 || df88VersionCount(t, p, "b", "b") != 2 {
		t.Fatalf("same-ETag concurrent metadata writer was not protected: %+v", res)
	}
	cfg := p.cfg()
	cfg.Bucket, cfg.Key = "b", "a"
	d, e := fetchSourceDescriptor(cfg)
	mustOK(t, e)
	if d.Metadata["writer"] != "other" || !bytes.Equal(getSyncObjectBytes(t, p.ts, p.creds, p.region, "b", "a"), a) {
		t.Fatal("same-ETag write lost metadata")
	}
}
