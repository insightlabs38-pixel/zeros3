package main

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestMA2660PointScanRejectsSizeDriftBeforeUpload(t *testing.T) {
	for _, mode := range []string{"clean", "empty", "growth", "shrink", "replacement"} {
		t.Run(mode, func(t *testing.T) {
			p := newDF86Peer(t, "point")
			local := filepath.Join(t.TempDir(), "source")
			initial := genRandomBytes(2660, 8192)
			if mode == "empty" {
				initial = nil
			}
			if mode == "shrink" {
				initial = genRandomBytes(2663, 1<<20)
			}
			mustOK(t, os.WriteFile(local, initial, 0600))
			observed, err := os.Stat(local)
			mustOK(t, err)
			previous := []byte("already-committed destination")
			_, err = p.srv.store.PutObject("point", "once", previous, "application/octet-stream", nil)
			mustOK(t, err)
			mutates := mode != "clean" && mode != "empty"
			var change sync.Once
			var wire sync.Mutex
			uploads := int64(0)
			p.mu.Lock()
			p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
				if r.URL.Path == zeros3BulkUploadPath || strings.HasPrefix(r.URL.Path, zeros3SyncChunksPrefix) {
					if r.Method == http.MethodPut || r.Method == http.MethodPost {
						wire.Lock()
						uploads += r.ContentLength
						wire.Unlock()
					}
				}
				if !mutates || r.URL.Path != zeros3SyncInfoPath {
					return false
				}
				change.Do(func() {
					var e error
					switch mode {
					case "growth":
						f, openErr := os.OpenFile(local, os.O_APPEND|os.O_WRONLY, 0)
						if openErr != nil {
							e = openErr
							break
						}
						_, e = f.Write(genRandomBytes(2661, 4<<20))
						if closeErr := f.Close(); e == nil {
							e = closeErr
						}
					case "shrink":
						e = os.Truncate(local, 4096)
					case "replacement":
						next := local + ".replacement"
						if e = os.WriteFile(next, genRandomBytes(2662, len(initial)), 0600); e == nil {
							e = os.Chtimes(next, observed.ModTime(), observed.ModTime())
						}
						if e == nil {
							e = os.Rename(next, local)
						}
					}
					if e != nil {
						t.Errorf("fixture mutation: %v", e)
					}
				})
				return false
			}
			p.mu.Unlock()
			cfg := p.cfg()
			cfg.LocalPath = local
			cfg.Bucket = "point"
			cfg.Key = "once"
			st, err := syncFile(cfg)
			neg := p.count(http.MethodPost+" "+zeros3SyncNegotiatePath) + p.count(http.MethodPost+" "+zeros3BulkNegotiatePath)
			commit := p.count(http.MethodPost + " " + zeros3SyncCommitPath)
			wire.Lock()
			sent := uploads
			wire.Unlock()
			t.Logf("MA2660 mode=%s negotiate=%d commit=%d upload_body=%d logical=%d", mode, neg, commit, sent, st.LogicalBytes)
			gone := getSyncObjectBytes(t, p.ts, p.creds, p.region, "point", "once")
			if mutates {
				if !errors.Is(err, errSyncLocalMutation) || commit != 0 || !bytes.Equal(gone, previous) {
					t.Fatalf("drift result: error=%v commits=%d body_match=%v", err, commit, bytes.Equal(gone, previous))
				}
				if os.Getenv("MA2660_ARM") == "control" {
					if neg == 0 || sent <= 0 {
						t.Fatalf("control did not enter upload: negotiate=%d sent=%d", neg, sent)
					}
				} else if neg != 0 || sent != 0 {
					t.Fatalf("source should be refused before negotiate/upload: %d/%d", neg, sent)
				}
			} else {
				mustOK(t, err)
				if commit != 1 || !bytes.Equal(gone, initial) || st.LogicalBytes != int64(len(initial)) {
					t.Fatal("stable source did not commit exactly")
				}
			}
		})
	}
}
