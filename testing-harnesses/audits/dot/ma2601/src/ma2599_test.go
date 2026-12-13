package main

import (
	"net/http"
	"sync/atomic"
	"testing"
)

func TestMA2599UploadRecoveryKeepsDestinationGeneration(t *testing.T) {
	old := bulkTargetBytes
	bulkTargetBytes = 64 << 10
	t.Cleanup(func() { bulkTargetBytes = old })
	a := genRandomBytes(259901, 2<<20)
	b := genRandomBytes(259902, 256<<10)
	root := t.TempDir()
	writeDirSyncTree(t, root, map[string][]byte{"a": a, "b": b})
	p := newDF86Peer(t, "b")
	same := []byte("unchanged prior content")
	_, err := p.srv.store.PutObject("b", "a", same, "application/octet-stream", nil)
	mustOK(t, err)
	var hit atomic.Int64
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != zeros3BulkUploadPath || hit.Add(1) != 2 {
			return false
		}
		if _, err := p.srv.store.PutObject("b", "a", same, "application/octet-stream", map[string]string{"writer": "other"}); err != nil {
			t.Error(err)
		}
		writeSyncError(w, 500, "InternalError", "injected second bulk upload failure")
		return true
	}
	cfg := p.cfg()
	cfg.Workers = 1
	res, e := syncDirectory(root, "b", "", cfg)
	mustOK(t, e)
	cfg.Bucket, cfg.Key = "b", "a"
	d, e := fetchSourceDescriptor(cfg)
	mustOK(t, e)
	if hit.Load() < 2 || res.Synced != 1 || res.Failed != 1 || df88VersionCount(t, p, "b", "a") != 2 || d.Metadata["writer"] != "other" {
		t.Fatalf("recovery refreshed destination precondition: %+v", res)
	}
}
