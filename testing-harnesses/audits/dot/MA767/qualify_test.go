package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMA767NativePublicationFallback(t *testing.T) {
	root := t.TempDir()
	w, e := OpenStore(root)
	mustOK(t, e)
	mustOK(t, w.CreateBucket("b"))
	for i := range 244 {
		_, e := w.PutObject("b", fmt.Sprintf("root/%06d", i), p1cBody(i, 153), "application/x-test", nil)
		mustOK(t, e)
	}
	mustOK(t, w.Close())
	k := sha256.Sum256([]byte("MA767 publication qualification"))
	mustOK(t, os.WriteFile(filepath.Join(root, "journal", "metadata-page-key"), k[:], 0600))
	w, e = openStoreWithFeatures(root, true, true, false, false, false, storeResearch{snapshotPages: true})
	mustOK(t, e)
	defer w.Close()
	es, e := w.captureSnapshotEntries("b", "")
	mustOK(t, e)
	writes := 0
	withTestHook(t, func(p string) {
		if p == hookBundleSnapshotWritten {
			writes++
		}
	})
	for i, sh := range []string{"paged", "fallback", "empty", "legacy"} {
		w.writeSnapshotPages = sh != "legacy"
		entries := es
		if sh == "empty" {
			entries = nil
		}
		if sh == "fallback" {
			entries = append([]snapshotEntryV1(nil), es[:1]...)
			entries[0].ContentType = strings.Repeat("x", metaPageLimit)
		}
		d := snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: fmt.Sprintf("0190a000-0000-7000-8000-%012d", 767000+i), SourceBucket: "b", CreatedAt: time.Unix(1810000000, 0).UTC(), Entries: entries}
		wire, e := encodeSnapshotDescriptor(d)
		mustOK(t, e)
		exact := wire
		if w.writeSnapshotPages {
			exact, e = w.buildSnapshotPages(d, wire)
			mustOK(t, e)
		}
		mustOK(t, w.publishSnapshot(d))
		stored, e := os.ReadFile(w.snapshotPath(d.SnapshotID))
		mustOK(t, e)
		if !bytes.Equal(stored, exact) {
			t.Fatal("native bytes differ", sh)
		}
		if sh == "paged" && !bytes.HasPrefix(stored, []byte(snapshotPagesMagic)) || (sh == "fallback" || sh == "legacy") && !bytes.Equal(stored, wire) {
			t.Fatal("storage choice", sh)
		}
		got, port, e := w.readSnapshotFrame(d.SnapshotID)
		mustOK(t, e)
		if !reflect.DeepEqual(got, d) || !bytes.Equal(port, wire) || writes != i+1 {
			t.Fatal("portable descriptor/write-hook parity", sh)
		}
	}
}
