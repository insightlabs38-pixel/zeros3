package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma2041CacheBlocks(t *testing.T, dir string) int64 {
	t.Helper()
	p := filepath.Join(dir, remoteDiskCacheDir)
	entries, e := os.ReadDir(p)
	if e != nil {
		t.Fatal(e)
	}
	var n int64
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".rpc") {
			continue
		}
		i, e := entry.Info()
		if e != nil {
			t.Fatal(e)
		}
		n += i.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return n
}
func ma2041SignedRanges(t *testing.T, s *Store, keys []string, want map[string][]byte) time.Duration {
	t.Helper()
	f, sign := newTestServerAndSignerFor(t, s)
	front := httptest.NewServer(f)
	defer front.Close()
	client := front.Client()
	begin := time.Now()
	// Read one page-sized slice of each independently promoted member,
	// then revisit a disjoint offset far into it. Never read sequential.
	for _, offset := range []int64{17437, 621301, 187799, 328721} {
		for _, k := range keys {
			size := int64(len(want[k]))
			lo := offset % (size - 4096)
			hi := lo + 4095
			h := map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", lo, hi)}
			resp := doSignedRequest(t, client, front.URL, sign, http.MethodGet, "/b/"+k, nil, h)
			got, e := io.ReadAll(resp.Body)
			resp.Body.Close()
			if e != nil || resp.StatusCode != http.StatusPartialContent || !bytes.Equal(got, want[k][lo:hi+1]) {
				t.Fatalf("%s signed range %d %v", k, resp.StatusCode, e)
			}
		}
	}
	return time.Since(begin)
}
func TestMA2041AlignedDiskPagesOnSignedArchiveRanges(t *testing.T) {
	r := newDF22Remote(t)
	oldD, oldM := remoteDiskCacheBytes, remoteCacheBytes
	defer func() { remoteDiskCacheBytes, remoteCacheBytes = oldD, oldM; ma2038Aligned.Store(false) }()
	remoteCacheBytes = 256 << 10
	for _, family := range []string{"curl", "zstd"} {
		for rep := range 2 {
			for step := range 3 {
				mode := (rep + step) % 3
				alt, memo := mode != 0, mode == 2
				ma2041Memo.Store(memo)
				remoteDiskCacheBytes = 0
				dir, _, old := lr642Seed(t, family)
				var fs syscall.Statfs_t
				if e := syscall.Statfs(dir, &fs); e != nil || fs.Type != 0xef53 {
					t.Fatalf("ext4 required: %x %v", fs.Type, e)
				}
				df22Init(t, dir, r, fmt.Sprintf("ma2041-%s-%d-%d", family, mode, rep))
				repack, e := tierRebalance(dir, rebalanceOptions{Apply: true, Offload: true, Compress: true, TargetBytes: 512 << 10})
				if e != nil || repack.Offload == nil || repack.Offload.Packs < 2 {
					t.Fatalf("real remote placement %v %+v", e, repack)
				}
				closeRemoteStore(dir)
				remoteDiskCacheBytes = 16 << 20
				ma2038Aligned.Store(alt)
				var keys []string
				for k, b := range old {
					if len(b) > 512<<10 {
						keys = append(keys, k)
					}
				}
				slices.Sort(keys)
				keys = keys[:min(6, len(keys))]
				if len(keys) < 2 {
					t.Fatal("too few history files")
				}
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				for _, k := range keys {
					h := historyFor(t, s, "b", k)
					if len(h) < 2 {
						t.Fatal("history missing", k)
					}
					if _, _, e = s.RestoreObjectVersion("b", k, h[0].versionID); e != nil {
						t.Fatal(e)
					}
				}
				rs, e := remoteStoreFor(dir)
				if e != nil {
					t.Fatal(e)
				}
				before := rs.snapshot()
				cold := ma2041SignedRanges(t, s, keys, old)
				df80Idle(t, rs)
				after := rs.snapshot()
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				closeRemoteStore(dir)
				n := ma2041CacheBlocks(t, dir)
				s, e = OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				rs, e = remoteStoreFor(dir)
				if e != nil {
					t.Fatal(e)
				}
				start := rs.snapshot()
				fa, ha := ma2041TagFetch.Load(), ma2041TagHit.Load()
				warm := ma2041SignedRanges(t, s, keys, old)
				df80Idle(t, rs)
				end := rs.snapshot()
				if before.GetBytes >= after.GetBytes || end.GetBytes != start.GetBytes || end.DiskHits <= start.DiskHits {
					t.Fatal("cold/retained remote page proof failed")
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				closeRemoteStore(dir)
				t.Logf("MA2041 row family=%s rep=%d layout=%d exact=%d cold_get=%d cold_wire=%d writes=%d ext4=%d warm_hit=%d warm_wire=%d cold_ns=%d warm_ns=%d tag_reads=%d tag_hits=%d",
					family, rep, mode, 8*len(keys), after.Gets-before.Gets, after.GetBytes-before.GetBytes, after.DiskWrites-before.DiskWrites, n, end.DiskHits-start.DiskHits, end.GetBytes-start.GetBytes, cold.Nanoseconds(), warm.Nanoseconds(), ma2041TagFetch.Load()-fa, ma2041TagHit.Load()-ha)
			}
		}
	}
}
