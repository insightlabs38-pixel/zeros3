package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"reflect"
	"testing"
	"time"
)

func TestMA3187PortableHashAndRestore(t *testing.T) {
	for _, paged := range []bool{false, true} {
		t.Run(fmt.Sprint(paged), func(t *testing.T) {
			srv, _, cfg, closeFn := newSnapshotTestServer(t, "b")
			defer closeFn()
			if paged {
				mustOK(t, srv.store.enableSnapshotPages())
			}
			keys := []string{"a", "a\u2028\u2029", "a/<>&", "a/雪", "x?%", "y\\z"}
			for i, key := range keys {
				_, e := srv.store.PutObject("b", key, genRandomBytes(int64(417+i), 1049+i), "application/octet-stream", nil)
				mustOK(t, e)
			}
			snap, e := createSnapshotRemote(cfg, "b", "")
			mustOK(t, e)
			direct, frame, e := srv.store.readSnapshotFrame(snap.SnapshotID)
			mustOK(t, e)
			hash, e := snapshotPortableIdentityHash(direct)
			mustOK(t, e)
			if hash != sha256.Sum256(frame) {
				t.Fatal("portable hash changed")
			}
			slim, unused, fi, e := srv.store.readSnapshotFrameStatMode(snap.SnapshotID, false)
			mustOK(t, e)
			if fi == nil || !reflect.DeepEqual(direct, slim) || (paged && len(unused) != 0) {
				t.Fatal("nonportable decode changed descriptor or retained frame", paged, len(unused))
			}
			noFrameReader, _, e := srv.store.readSnapshotStat(snap.SnapshotID)
			mustOK(t, e)
			if !reflect.DeepEqual(noFrameReader, direct) {
				t.Fatal("session descriptor drifted")
			}
			// Preserve the canonical empty/offset-time digest edge without making a tree.
			edge := direct
			edge.Entries = nil
			edge.CreatedAt = time.Date(2026, 12, 14, 10, 42, 1, 1504, time.FixedZone("fixture", 19800))
			b, e := encodeSnapshotDescriptor(edge)
			mustOK(t, e)
			sum, e := snapshotPortableIdentityHash(edge)
			mustOK(t, e)
			if sum != sha256.Sum256(b) {
				t.Fatal("empty/non-UTC portable identity changed")
			}
			s, r := fb02OpenSession(t, cfg, snap.SnapshotID)
			if s != 200 || r.Entries != len(keys) {
				t.Fatal("open", s, r.Entries)
			}
			for i, key := range append(keys, "nope") {
				x, a := fb02SnapshotGet(t, cfg, snap.SnapshotID, key, "")
				y, b := fb02SnapshotGet(t, cfg, snap.SnapshotID, key, r.Session)
				if (i < len(keys) && x != 200) || (i >= len(keys) && x != 404) || x != y || !bytes.Equal(a, b) {
					t.Fatal("signed restore response changed", key, x, y)
				}
			}
			t.Logf("MA3187 exact portable frame and signed responses=%d paged=%t", len(keys)+1, paged)
		})
	}
}
