package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestBacklogNativeRawReachManifest2708(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	src := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/src"
	var keys []string
	var bodies [][]byte
	var staged []TransactionChange
	flush := func() {
		if len(staged) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: staged})
			must(e)
			staged = nil
		}
	}
	must(filepath.WalkDir(src, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 4096 {
			return filepath.SkipAll
		}
		if !d.Type().IsRegular() || filepath.Ext(p) != ".go" {
			return nil
		}
		v, e := os.ReadFile(p)
		if e != nil {
			return e
		}
		if len(v) == 0 || len(v) > 256<<10 {
			return nil
		}
		key, e := filepath.Rel(src, p)
		if e != nil {
			return e
		}
		keys = append(keys, key)
		bodies = append(bodies, v)
		staged = append(staged, TransactionChange{Put: "s3://fixture/" + key, Base64: v})
		if len(staged) >= 128 {
			flush()
		}
		return nil
	}))
	flush()
	must(s.Close())
	s, e = openStoreWith(root, true, nsCheckpointDefault(), true)
	must(e)
	defer s.Close()
	var entries []*objectEntry
	for _, key := range keys {
		obj, e := s.objFind("fixture", key)
		must(e)
		if obj == nil {
			t.Fatal("actual root absent")
		}
		entries = append(entries, obj)
	}
	if len(entries) < 3500 {
		t.Fatal("actual root count", len(entries))
	}
	h := &packHandles{}
	defer h.close()
	for i, obj := range entries {
		a := s.analyzeManifest(obj.manifestUUID, obj.manifestSHA256, h, false)
		b := s.analyzeManifestRaw(obj.manifestUUID, obj.manifestSHA256, h, false)
		bd, e := b.objectDigest()
		must(e)
		digest, e := decodeHexSHA256(a.objSHA)
		must(e)
		if !a.ok || !b.ok || a.loaded != b.loaded || a.sha != b.sha || a.total != b.total || digest != bd || b.objectHex() != a.objSHA || !b.objBinary || !bytes.Equal(a.sums, b.sums) || !slices.Equal(a.ends, b.ends) || a.tree != b.tree || len(a.issues) != 0 || len(b.issues) != 0 || sha256.Sum256(bodies[i]) != bd {
			t.Fatal("exact native binary verdict", i)
		}
	}
	t.Logf("actual struct size stock=%d reference=%d", reflect.TypeOf(reachManifest{}).Size(), reflect.TypeOf(reachManifest{}).Size())
	for rep := 0; rep < 5; rep++ {
		for a0 := 0; a0 < 2; a0++ {
			arm := (a0 + rep) % 2
			runtime.GC()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			at := time.Now()
			var total int64
			var stock []*reachManifest
			var alt []*reachManifest
			for _, obj := range entries {
				if arm == 0 {
					v := s.analyzeManifest(obj.manifestUUID, obj.manifestSHA256, h, false)
					if !v.ok {
						t.Fatal(v.issues)
					}
					stock = append(stock, v)
					total += v.total
				} else {
					v := s.analyzeManifestRaw(obj.manifestUUID, obj.manifestSHA256, h, false)
					if !v.ok {
						t.Fatal(v.issues)
					}
					alt = append(alt, v)
					total += v.total
				}
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&m1)
			t.Logf("actual native binary roots=%d arm=%d rep=%d total=%d scan wall=%s alloc=%d", len(entries), arm, rep, total, wall, m1.TotalAlloc-m0.TotalAlloc)
			runtime.KeepAlive(stock)
			runtime.KeepAlive(alt)
		}
	}
	for i, key := range keys {
		_, v, e := s.GetObject("fixture", key)
		must(e)
		if !bytes.Equal(v, bodies[i]) {
			t.Fatal("actual current", i)
		}
	}
	opt := MaintOptions{reuse: true, Wait: time.Second}
	rep, e := s.maintainOnline(t.Context(), opt)
	must(e)
	if !rep.LiveSetOK || s.graph == nil {
		t.Fatal("actual native raw graph build", rep.GraphMark, rep.Issues)
	}
	for i := 0; i < 40; i++ {
		_, e = s.PutObject("fixture", keys[i], append(bytes.Clone(bodies[i]), []byte("\n// later\n")...), "", nil)
		must(e)
	}
	rep, e = s.maintainOnline(t.Context(), opt)
	must(e)
	if !rep.LiveSetOK || rep.GraphMark != "delta" {
		t.Fatal("actual raw delta", rep.GraphMark, rep.Issues)
	}
	rep, e = s.maintainOnline(t.Context(), MaintOptions{reuse: false, Wait: time.Second})
	must(e)
	if !rep.LiveSetOK {
		t.Fatal("actual explicit full graph audit", rep.Issues)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}

func TestBacklogNativeRawReachLegacy2708(t *testing.T) {
	t.Setenv("ZEROS3_MANIFEST_BINARY", "off")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("fixture"); e != nil {
		t.Fatal(e)
	}
	body := []byte("actual legacy JSON manifest body")
	obj, e := s.PutObject("fixture", "key", body, "", nil)
	if e != nil {
		t.Fatal(e)
	}
	h := &packHandles{}
	defer h.close()
	v := s.analyzeManifestRaw(obj.manifestUUID, obj.manifestSHA256, h, false)
	want := sha256.Sum256(body)
	got, e := v.objectDigest()
	if e != nil || v.objBinary || got != want || !v.objectMatches(want) {
		t.Fatal("exact legacy", e)
	}
	v.objSHA = "not-hex"
	if _, e = v.objectDigest(); e == nil {
		t.Fatal("exact malformed legacy behavior")
	}
}
