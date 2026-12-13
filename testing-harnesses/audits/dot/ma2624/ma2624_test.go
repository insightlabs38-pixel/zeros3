package main

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
)

func TestMA2624SameETagNativePointWrites(t *testing.T) {
	old := genRandomBytes(261801, 250000)
	updated := genRandomBytes(261802, 255000)
	fn := filepath.Join(t.TempDir(), "body")
	mustOK(t, os.WriteFile(fn, updated, 0600))
	for _, mode := range []string{"sync", "replicate"} {
		for _, change := range []string{"none", "body", "metadata"} {
			t.Run(mode+"/"+change, func(t *testing.T) {
				p := newDF86Peer(t, "b")
				cfg := p.cfg()
				cfg.Bucket, cfg.Key, cfg.LocalPath = "b", "target", fn
				start, e := p.srv.store.PutObject("b", "target", old, "application/octet-stream", nil)
				mustOK(t, e)
				var seen atomic.Bool
				var same atomic.Bool
				p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
					if change == "none" || r.URL.Path != zeros3SyncCommitPath || seen.Swap(true) {
						return false
					}
					foreign := old
					if change == "body" {
						foreign = []byte("different body")
					}
					ent, e := p.srv.store.PutObject("b", "target", foreign, "application/octet-stream", map[string]string{"writer": "other"})
					if e != nil {
						t.Error(e)
						return false
					}
					same.Store(ent.etag == start.etag)
					return false
				}
				if mode == "sync" {
					_, e = syncFile(cfg)
				} else {
					src := newDF86Peer(t, "b")
					_, e = src.srv.store.PutObject("b", "source", updated, "application/octet-stream", nil)
					mustOK(t, e)
					sc := src.cfg()
					sc.Bucket, sc.Key = "b", "source"
					_, e = replicateObject(replicateConfig{Source: sc, Dest: cfg})
				}
				got := getSyncObjectBytes(t, p.ts, p.creds, p.region, "b", "target")
				desc, er := fetchSourceDescriptor(cfg)
				mustOK(t, er)
				v := df88VersionCount(t, p, "b", "target")
				applied := bytes.Equal(got, updated)
				hasWriter := desc.Metadata["writer"] == "other"
				t.Logf("MA2624 mode=%s changed=%s same_etag=%t apply=%t writer_current=%t versions=%d error=%v", mode, change, same.Load(), applied, hasWriter, v, e)
				switch change {
				case "none":
					if e != nil || !applied || v != 2 {
						t.Fatal("wrong clean control")
					}
				case "body":
					if e == nil || applied || same.Load() || !hasWriter || v != 2 {
						t.Fatal("wrong different-content control")
					}
				case "metadata":
					if e == nil || applied || !same.Load() || !hasWriter || v != 2 {
						t.Fatal("generation check did not protect the later metadata")
					}
				}
				if seen.Load() != (change != "none") {
					t.Fatal("intervening write was not actually reached")
				}
			})
		}
	}
}
