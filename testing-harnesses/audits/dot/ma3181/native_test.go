package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestMA3181ExactManySnapshotIDs(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprint(paged), func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			if paged {
				mustOK(t, srv.store.enableSnapshotPages())
			}
			const n = 64
			keys := make([]string, 0, n)
			ids := map[string]string{}
			for i := 0; i < n; i++ {
				key := fmt.Sprintf("src/a ü%%/key-%03d", i)
				keys = append(keys, key)
				old, e := srv.store.PutObject("b", key, genRandomBytes(8674+int64(i), 1710+i), "text/plain", map[string]string{"n": fmt.Sprint(i)})
				mustOK(t, e)
				ids[key] = old.manifestUUID
			}
			d, e := createSnapshotRemote(cfg, "b", "src")
			mustOK(t, e)
			for _, key := range keys {
				_, e := srv.store.PutObject("b", key, []byte("updated: "+key), "application/octet-stream", nil)
				mustOK(t, e)
			}
			code, sess := fb02OpenSession(t, cfg, d.SnapshotID)
			if code != 200 || sess.Entries != n {
				t.Fatal("session unavailable", code, sess.Entries)
			}
			ix, e := srv.snapSessions.lookup(srv.store, sess.Session, d.SnapshotID)
			mustOK(t, e)
			if ix == nil || len(ix.mans) != n {
				t.Fatal("missing compact index")
			}
			exact := 0
			for _, k := range append(keys, "src/a ü%/key-064", "src/empty") {
				status, want := fb02SnapshotGet(t, cfg, d.SnapshotID, k, "")
				foundID, exists := ids[k]
				if exists {
					i, found := ix.find(k)
					if status != 200 || !found || ix.manifestID(i) != foundID {
						t.Fatal("wrong identity", k, i, status)
					}
				} else if status != 404 {
					t.Fatal("unexpected key", k, status)
				}
				gotState, got := fb02SnapshotGet(t, cfg, d.SnapshotID, k, sess.Session)
				if status != gotState || !bytes.Equal(want, got) {
					t.Fatal("signed replay changed", k, gotState, status)
				}
				exact++
			}
			closeSnapshotSession(cfg, sess.Session)
			good, expected := fb02SnapshotGet(t, cfg, d.SnapshotID, keys[7], "")
			got, actual := fb02SnapshotGet(t, cfg, d.SnapshotID, keys[7], sess.Session)
			if good != 200 || got != good || !bytes.Equal(expected, actual) {
				t.Fatal("closed session fallback changed", got)
			}
			t.Logf("MA3181 exact signed descriptor comparisons=%d paged=%t distinct=%d", exact+1, paged, len(ids))
		})
	}
}
