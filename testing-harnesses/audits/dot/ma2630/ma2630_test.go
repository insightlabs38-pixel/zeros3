package main

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestMA2630DeleteAfterUnacknowledgedCreate(t *testing.T) {
	t.Run("retained_history", func(t *testing.T) { checkMA2630Deleted(t, false) })
	t.Run("pruned_history", func(t *testing.T) { checkMA2630Deleted(t, true) })
}

func checkMA2630Deleted(t *testing.T, prune bool) {
	root := t.TempDir()
	a := genRandomBytes(263001, 180000)
	z := genRandomBytes(263002, 210000)
	writeDirSyncTree(t, root, map[string][]byte{"a": a, "z": z})
	p := newDF86Peer(t, "b")
	var hit, deleted atomic.Bool
	var deleteHistory atomic.Uint64
	p.intercept = func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != nativeBatchCommit || hit.Swap(true) {
			return false
		}
		response := httptest.NewRecorder()
		p.srv.ServeHTTP(response, r)
		if response.Code != http.StatusOK {
			t.Error("batch did not reach native server", response.Code)
		}
		if _, e := p.srv.store.lookupObject("b", "a"); e != nil {
			t.Error("batch had not published target", e)
		} else {
			if e := p.srv.store.DeleteObject("b", "a"); e != nil {
				t.Error(e)
			}
			if _, e := p.srv.store.lookupObject("b", "a"); errors.Is(e, errNoSuchKey) {
				deleted.Store(true)
				history, _, e := p.srv.store.ListVersions("b", "a")
				if e != nil {
					t.Error(e)
				}
				for _, v := range history {
					if v.reason == historyReasonDeleted {
						deleteHistory.Store(max(deleteHistory.Load(), v.seq))
					}
				}
				if prune {
					zero := 0
					plan, e := p.srv.store.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: "a", KeepLast: &zero})
					if e != nil {
						t.Error(e)
					} else if e = p.srv.store.ApplyHistoryPrune(&plan); e != nil {
						t.Error(e)
					}
					still, _, e := p.srv.store.ListVersions("b", "a")
					if e != nil || len(still) != 0 {
						t.Error("prune did not clear last history row", len(still), e)
					}
				}
			} else {
				t.Error("target not deleted", e)
			}
		}
		panic(http.ErrAbortHandler)
	}
	result, e := syncDirectory(root, "b", "", p.cfg())
	mustOK(t, e)
	_, e = p.srv.store.lookupObject("b", "a")
	absent := errors.Is(e, errNoSuchKey)
	other := getSyncObjectBytes(t, p.ts, p.creds, p.region, "b", "z")
	var aExact bool
	if e == nil {
		aExact = bytes.Equal(getSyncObjectBytes(t, p.ts, p.creds, p.region, "b", "a"), a)
	}
	if prune {
		t.Logf("MA2630 pruned_history deleted_before_reply=%t archive_sequence=%d final_absent=%t resurrected_exact=%t neighbor_exact=%t synced=%d failed=%d", deleted.Load(), deleteHistory.Load(), absent, aExact, bytes.Equal(other, z), result.Synced, result.Failed)
	} else {
		t.Logf("MA2630 deleted_before_reply=%t archive_sequence=%d final_absent=%t resurrected_exact=%t neighbor_exact=%t synced=%d failed=%d", deleted.Load(), deleteHistory.Load(), absent, aExact, bytes.Equal(other, z), result.Synced, result.Failed)
	}
	if !hit.Load() || !deleted.Load() || !bytes.Equal(other, z) {
		t.Fatal("did not exercise controlled delete and exact neighbor")
	}
	if !absent {
		t.Errorf("ambiguous create replay resurrected an independently deleted object: %+v", result)
	}
}
