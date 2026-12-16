package main

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func TestMA4408RemoteProjection(t *testing.T) {
	t.Setenv("ZEROS3_REMOTE_ACCESS_KEY_ID", "local-ma4408")
	t.Setenv("ZEROS3_REMOTE_SECRET_ACCESS_KEY", "local-ma4408")
	for _, shape := range []struct {
		name                 string
		total, remote, width int
	}{
		{"sparse", 8192, 37, 1}, {"singles", 8192, 8192, 1}, {"bundles", 8192, 8192, 16}, {"one-bundle", 8192, 8192, 8192},
	} {
		t.Run(shape.name, func(t *testing.T) {
			dir := t.TempDir()
			conf := remoteConfig{Endpoint: "http://127.0.0.1:1", Bucket: "archive", Region: "us-east-1", Cleaning: &remoteCleaning{StorageGBMonth: .1, ReadGB: .2}}
			ok4396(t, RemoteInit(dir, conf))
			s, e := OpenStore(dir)
			ok4396(t, e)
			defer s.Close()
			st := &packState{packs: make([]packInfo, shape.total), gone: make([]uint64, (shape.total+63)/64)}
			var uses []packUsage
			for i := range st.packs {
				path := filepath.Join(dir, fmt.Sprintf("stub-%06d", i))
				st.packs[i] = packInfo{path: path}
				if (i*4369)%shape.total >= shape.remote {
					continue
				}
				r := &remoteBody{root: s.root, side: remoteSidecar{Key: fmt.Sprint(i / shape.width), Size: 1 << 20, ObjectSize: int64(shape.width) << 20}}
				registerRemoteBody(path, r)
				t.Cleanup(func() { unregisterRemoteBody(path) })
				// Most paths are deliberately absent (stat absence -> youngest zero).
				// Real mtime and mixed-usage decisions are represented in every dense fixture.
				if i%11 == 0 {
					ok4396(t, os.WriteFile(path, []byte("stat-geometry-fixture"), 0600))
					at := ma4396Now.Add(-time.Duration(i%200) * 24 * time.Hour)
					ok4396(t, os.Chtimes(path, at, at))
				}
				if i%6 == 4 {
					st.gone[i>>6] |= 1 << uint(i&63)
					continue
				}
				if i%3 != 1 {
					uses = append(uses, packUsage{idx: int32(i), LiveRecords: 1, LiveBytes: int64(i % 4096)})
				}
			}
			var rr MaintReport
			ma4396Stats.Store(0)
			want := s.ma4396RemoteCleanStock(st, uses, &rr)
			stats := ma4396Stats.Load()
			if len(want) == 0 || stats != int64(len(want)) {
				t.Fatal("bad roster", len(want), stats)
			}
			for r := range 5 {
				for j := range 2 {
					stock := (j+r)%2 == 0
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					start := time.Now()
					ma4396Stats.Store(0)
					var got map[int32]bool
					var mr MaintReport
					for range 5 {
						mr = MaintReport{}
						if stock {
							got = s.ma4396RemoteCleanStock(st, uses, &mr)
						} else {
							got = s.remoteCleanSelect(st, uses, &mr)
						}
					}
					elapsed := time.Since(start).Nanoseconds()
					runtime.ReadMemStats(&y)
					if ma4396Stats.Load() != 5*stats || !reflect.DeepEqual(want, got) || rr.RemoteCleanObjects != mr.RemoteCleanObjects {
						t.Fatal("projection changed", stock, len(want), len(got), rr.RemoteCleanObjects, mr.RemoteCleanObjects)
					}
					t.Logf("MA4408 stock=%t round=%d alloc=%d wall_ns=%d roster=%d chosen=%d", stock, r, y.TotalAlloc-x.TotalAlloc, elapsed, len(want), rr.RemoteCleanObjects)
				}
			}
		})
	}
}
