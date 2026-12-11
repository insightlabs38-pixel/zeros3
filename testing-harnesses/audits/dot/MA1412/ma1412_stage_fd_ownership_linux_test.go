package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMA1412StageFDOwnership(t *testing.T) {
	g1CDCSpecific(t, "layout")
	t.Setenv("ZEROS3_MAINT_WORKERS", "2")
	for _, many := range []bool{false, true} {
		t.Run(fmt.Sprint("many=", many), func(t *testing.T) {
			const n = 3200
			root := t.TempDir()
			s, e := OpenStore(root)
			mustOK(t, e)
			mustOK(t, s.CreateBucket("b"))
			want := make([][]byte, n)
			keys := make([]string, n)
			for i := range n {
				keys[i] = fmt.Sprintf("tenant-%d/k-%06d", i%4, i/4)
				width := 1024
				if i%3 == 0 {
					width = 4096
				}
				want[i] = df72Text(i+2900, width)
				_, e = s.PutObject("b", keys[i], want[i], "text/plain", nil)
				mustOK(t, e)
				if many && (i+1)%80 == 0 {
					s.sealSegments()
				}
			}
			s.sealSegments()
			mustOK(t, s.Close())

			for pair := range 2 {
				var prev []string
				for slot := range 2 {
					mode := (pair + slot) % 2
					t.Setenv("ZEROS3_MAINT_WORKERS", fmt.Sprint(mode+1))
					dir := t.TempDir()
					copyTreeT(t, root, dir)
					r, e := repackStore(dir, repackOptions{TargetBytes: 2 << 20, MaxLivePercent: 50, RawMinBenefit: archiveMinBenefit, Compress: true})
					handles, he := os.ReadDir("/proc/self/fd")
					mustOK(t, he)
					for _, handle := range handles {
						name, he := os.Readlink(filepath.Join("/proc/self/fd", handle.Name()))
						if he == nil && strings.HasPrefix(name, dir+string(filepath.Separator)) && strings.Contains(name, "/packs/") {
							t.Fatal("offline staging file descriptor leaked", name)
						}
					}
					mustOK(t, e)
					if r.PacksWritten == 0 {
						t.Fatal("no native staging")
					}
					st, e := OpenStore(dir)
					mustOK(t, e)
					v, e := st.Verify(true)
					mustOK(t, e)
					if !v.OK() {
						t.Fatal("verify")
					}
					ids := []string{}
					for _, p := range st.packSnap().packs {
						ids = append(ids, filepath.Base(p.path))
					}
					slices.Sort(ids)
					if slot == 0 {
						prev = ids
					} else if !slices.Equal(ids, prev) {
						t.Fatal("pack IDs changed", prev, ids)
					}
					for i := 0; i < n; i += 17 {
						_, got, e := st.GetObject("b", keys[i])
						mustOK(t, e)
						if !bytes.Equal(got, want[i]) {
							t.Fatal("data changed", i)
						}
					}
					mustOK(t, st.Close())
					t.Logf("MA1412 many=%t workers=%d pair=%d copied=%d", many, mode+1, pair, r.RecordsCopied)
				}
			}
		})
	}
}

func TestMA1412StageHandleScope(t *testing.T) {
	for _, tc := range []struct {
		name string
		enc  packEncoding
		want bool
	}{
		{"offline-normal", packEncoding{offlineRepack: true, isolate: true}, true},
		{"online-default-nil-checkpoint", packEncoding{isolate: true}, false},
		{"online-budgeted", packEncoding{isolate: true, checkpoint: func() error { return nil }}, false},
		{"offline-verified-raw", packEncoding{offlineRepack: true, isolate: true, verifiedRaw: true}, false},
		{"other-replacement", packEncoding{Compress: true}, false},
	} {
		if got := tc.enc.useOfflineStageHandles(); got != tc.want {
			t.Fatal(tc.name, got, tc.want)
		}
	}
}
