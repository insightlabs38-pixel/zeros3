package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogTmp332(t *testing.T) {
	for _, n := range []int{16, 512, 4096} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			body := bytes.Repeat([]byte("real local object to survive reclaimed staging"), 4096)
			if _, e = seal199Put(s, "b", "persistent", body, "application/octet-stream", nil); e != nil {
				t.Fatal(e)
			}
			p := filepath.Join(dir, "tmp")
			old := time.Now().Add(-2 * time.Hour)
			packOld := 0
			for i := 0; i < n; i++ {
				prefix := maintStagingPrefixes[i%len(maintStagingPrefixes)]
				if prefix == "pack-" {
					packOld++
				}
				name := filepath.Join(p, fmt.Sprintf("%s%d.tmp", prefix, i))
				if e = os.WriteFile(name, bytes.Repeat([]byte{byte(i)}, 4096), 0600); e != nil {
					t.Fatal(e)
				}
				if e = os.Chtimes(name, old, old); e != nil {
					t.Fatal(e)
				}
			}
			for _, name := range []string{"unknown-old.tmp", "pack-recent.tmp", "auth-no-suffix"} {
				dest := filepath.Join(p, name)
				if e = os.WriteFile(dest, []byte("preserve"), 0600); e != nil {
					t.Fatal(e)
				}
				if name != "pack-recent.tmp" {
					if e = os.Chtimes(dest, old, old); e != nil {
						t.Fatal(e)
					}
				}
			}
			if e = os.Mkdir(filepath.Join(p, "pack-directory.tmp"), 0700); e != nil {
				t.Fatal(e)
			}
			if raced, e := openStoreWith(dir, true, true, true); e == nil {
				raced.Close()
				t.Fatal("maintenance writer admitted during live owner")
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			at := time.Now()
			shared, e := OpenStoreShared(dir)
			if e != nil {
				t.Fatal(e)
			}
			sharedOpen := time.Since(at)
			if _, e = os.Stat(filepath.Join(p, "cas-0.tmp")); e != nil {
				t.Fatal("shared open removed staging", e)
			}
			if _, e = os.Stat(filepath.Join(p, "pack-2.tmp")); e != nil {
				t.Fatal("shared open removed old pack", e)
			}
			if e = shared.Close(); e != nil {
				t.Fatal(e)
			}
			at = time.Now()
			ordinary, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			ordinaryOpen := time.Since(at)
			if _, e = os.Stat(filepath.Join(p, "cas-0.tmp")); e != nil {
				t.Fatal("ordinary open removed staging", e)
			}
			for i := 0; i < n; i++ {
				prefix := maintStagingPrefixes[i%len(maintStagingPrefixes)]
				_, e = os.Stat(filepath.Join(p, fmt.Sprintf("%s%d.tmp", prefix, i)))
				if prefix == "pack-" {
					if !os.IsNotExist(e) {
						t.Fatal("existing owner sweep did not remove old pack", i, e)
					}
				} else if e != nil {
					t.Fatal("owner removed unrelated stale staging", i, e)
				}
			}
			if e = ordinary.Close(); e != nil {
				t.Fatal(e)
			}
			at = time.Now()
			m, e := openStoreWith(dir, true, true, true)
			if e != nil {
				t.Fatal(e)
			}
			defer m.Close()
			exclusiveOpen := time.Since(at)
			for _, name := range []string{"unknown-old.tmp", "pack-recent.tmp", "auth-no-suffix", "pack-directory.tmp"} {
				if _, e = os.Stat(filepath.Join(p, name)); e != nil {
					t.Fatal(e)
				}
			}
			at = time.Now()
			deleted, due := m.maintSweepTmp(time.Now())
			sweep := time.Since(at)
			if deleted != n-packOld || due.IsZero() {
				t.Fatal("native age-scoped sweep", deleted, due)
			}
			for _, name := range []string{"unknown-old.tmp", "pack-recent.tmp", "auth-no-suffix", "pack-directory.tmp"} {
				if _, e = os.Stat(filepath.Join(p, name)); e != nil {
					t.Fatal("unrelated staging removed", name, e)
				}
			}
			ent, man, e := m.headServed("b", "persistent")
			if e != nil || ent.size != int64(len(body)) {
				t.Fatal("native retained object", e)
			}
			got, e := m.readServedRange(man, 0, ent.size)
			if e != nil || !bytes.Equal(body, got) {
				t.Fatal("exact native bytes", e)
			}
			v, e := m.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("deep verify", e, v.Issues)
			}
			t.Logf("stale=%d old_pack_removed_on_open=%d removed_in_maintenance=%d reclaimed_logical=%d shared_open=%s ordinary_open=%s exclusive_open=%s native_sweep=%s kept=4 dirty_due=%v", n, packOld, deleted, n*4096, sharedOpen, ordinaryOpen, exclusiveOpen, sweep, !due.IsZero())
		})
	}
}
