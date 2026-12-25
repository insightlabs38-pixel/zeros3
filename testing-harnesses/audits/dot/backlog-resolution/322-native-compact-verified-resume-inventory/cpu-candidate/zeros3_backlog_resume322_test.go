package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func r322CPU() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func r322Mark(t *testing.T, dst string, rec *backupRecord, lines int64) {
	t.Helper()
	p := &restoreProgress{Format: 1, Lines: lines, Backup: rec.Backup, Record: rec.Sum, Inventory: rec.InventorySHA256}
	b, e := sealJSON(p, &p.Sum)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(dst, restoreProgressName), b, 0600); e != nil {
		t.Fatal(e)
	}
}
func TestBacklogResume322Native(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{16384} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			tmp := t.TempDir()
			src := filepath.Join(tmp, "src")
			art := filepath.Join(tmp, "artifact")
			img := filepath.Join(art, backupImageDir)
			if e = os.Mkdir(art, 0755); e != nil {
				t.Fatal(e)
			}
			s, e := openStoreWith(src, true, true, true)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < n; i++ {
				body := r318Payload(raw, i)
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), sink: looseSink{s.newCASBatch()}})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprint(i), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			inv := filepath.Join(art, backupInventoryName)
			f, e := os.Create(inv)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = f.WriteString(backupInventoryHeader); e != nil {
				t.Fatal(e)
			}
			st, e := captureStore(src, img, f, nil, nil)
			if e != nil {
				t.Fatal(e)
			}
			if e = f.Close(); e != nil {
				t.Fatal(e)
			}
			var victims []string
			var lines int64
			sum, sz, e := readBackupInventory(inv, func(l backupInventoryLine) error {
				lines++
				if !l.dir && l.size > 0 && strings.HasPrefix(l.path, "chunks/") && len(victims) < 2 {
					victims = append(victims, l.path)
				}
				return nil
			})
			if e != nil || len(victims) != 2 {
				t.Fatal(e)
			}
			rec := &backupRecord{Backup: "owned-local-backup", Sum: "owned-local-record", InventorySHA256: hex.EncodeToString(sum[:]), InventoryBytes: sz}
			if e = checkBackupImage(art, rec.InventorySHA256, sz, nil); e != nil {
				t.Fatal(e)
			}
			out := filepath.Join(tmp, "restored")
			if e = os.Mkdir(out, 0755); e != nil {
				t.Fatal(e)
			}
			dst := filepath.Join(out, backupImageDir)
			var first RemoteRestoreReport
			if e = restoreCopy(art, dst, rec, &first); e != nil || first.Files != st.Files || first.Resumed {
				t.Fatal("native fresh", e, first)
			}
			extra := filepath.Join(dst, "unrelated-staging")
			if e = os.Mkdir(extra, 0755); e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(extra, "item"), []byte("unlisted"), 0600); e != nil {
				t.Fatal(e)
			}
			// Check the established digest-before-prune boundary on the owned local restore.
			// A mismatched expected inventory must leave unrelated staging entries untouched.
			if n != 16384 {
				bad := *rec
				wrong := sha256.Sum256([]byte("different inventory receipt"))
				bad.InventorySHA256 = hex.EncodeToString(wrong[:])
				r322Mark(t, dst, &bad, lines)
				var rejected RemoteRestoreReport
				if e = restoreCopy(art, dst, &bad, &rejected); e == nil {
					t.Fatal("incorrect inventory receipt accepted")
				}
				if _, e = os.Stat(filepath.Join(extra, "item")); e != nil {
					t.Fatal("staging pruned before full verification", e)
				}
			}
			r322Mark(t, dst, rec, lines)
			if e = os.Remove(filepath.Join(dst, filepath.FromSlash(victims[0]))); e != nil {
				t.Fatal(e)
			}
			p := filepath.Join(dst, filepath.FromSlash(victims[1]))
			b, e := os.ReadFile(p)
			if e != nil {
				t.Fatal(e)
			}
			b[0] ^= 1
			if e = os.WriteFile(p, b, 0600); e != nil {
				t.Fatal(e)
			}
			var resumed RemoteRestoreReport
			runtime.GC()
			var a, z runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			cpuAt := r322CPU()
			e = restoreCopy(art, dst, rec, &resumed)
			elapsed := time.Since(at)
			cpuElapsed := r322CPU() - cpuAt
			runtime.ReadMemStats(&z)
			if e != nil || !resumed.Resumed || resumed.Files != first.Files || resumed.ReusedFiles != first.Files-2 || resumed.Bytes != first.Bytes {
				t.Fatal("actual resume exact counts", e, resumed, first)
			}
			if _, e = os.Stat(extra); !os.IsNotExist(e) {
				t.Fatal("ordinary extra remained", e)
			}
			if _, e = os.Stat(filepath.Join(dst, restoreProgressName)); !os.IsNotExist(e) {
				t.Fatal("checkpoint remained", e)
			}
			bytesInv, e := os.ReadFile(inv)
			if e != nil {
				t.Fatal(e)
			}
			if e = os.WriteFile(filepath.Join(out, backupInventoryName), bytesInv, 0600); e != nil {
				t.Fatal(e)
			}
			if e = checkBackupImage(out, rec.InventorySHA256, sz, nil); e != nil {
				t.Fatal("full identical restored inventory", e)
			}
			s, e = OpenStore(dst)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			for i := 0; i < n; i++ {
				_, m, e := s.headServed("b", fmt.Sprint(i))
				if e != nil {
					t.Fatal(e)
				}
				want := r318Payload(raw, i)
				b, e := s.readServedRange(m, 0, int64(len(want)))
				if e != nil || !bytes.Equal(b, want) {
					t.Fatal("native exact root", i, e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
			t.Logf("objects=%d paths=%d inventory=%d files=%d reused=%d copied=%d logical=%d wall=%s cpu=%s alloc=%d mallocs=%d", n, lines, sz, resumed.Files, resumed.ReusedFiles, resumed.Files-resumed.ReusedFiles, resumed.Bytes, elapsed, cpuElapsed, z.TotalAlloc-a.TotalAlloc, z.Mallocs-a.Mallocs)
		})
	}
}
