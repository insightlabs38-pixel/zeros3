package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func lr22Clone(src, dst string) error {
	return filepath.WalkDir(src, func(p string, ent fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		q := filepath.Join(dst, rel)
		if ent.IsDir() {
			return os.MkdirAll(q, 0700)
		}
		if !ent.Type().IsRegular() {
			return fmt.Errorf("unexpected non-regular store file %q", rel)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(q, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, in)
		if ce := out.Close(); err == nil {
			err = ce
		}
		return err
	})
}

func lr22Stage(t *testing.T, l *repLab, stage string) int64 {
	t.Helper()
	stats, e := l.s.computeStats(statsScope{})
	if e != nil {
		t.Fatal(e)
	}
	var blocks int64
	e = filepath.Walk(l.dir, func(_ string, i os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if i.Mode().IsRegular() {
			blocks += i.Sys().(*syscall.Stat_t).Blocks
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("LR22STAGE %s storeFileB=%d allocB=%d chunkFileB=%d repReferencedB=%d repMetaB=%d sealed=%d packedB=%d packedStoredLiveB=%d packedStoredDeadB=%d mixed=%d dead=%d openSegmentB=%d", stage,
		stats.ActualStoreFileBytes, blocks*512, stats.ChunkStoreFileBytes,
		stats.RepresentationReachableChunkBytes, stats.RepresentationMetadataFileBytes,
		stats.PackCount, stats.PackFileBytes, stats.PackedLiveBytes, stats.PackedDeadBytes, stats.PacksPartiallyDead, stats.PacksFullyDead, stats.OpenSegmentBytes)
	return blocks * 512
}

func lr22GC(t *testing.T, l *repLab, phase string) {
	t.Helper()
	l.offline(func() {
		g, e := gcCollect(l.dir, true)
		if e != nil || !g.LiveSetOK {
			t.Fatalf("GC %s: %+v %v", phase, g, e)
		}
		t.Logf("LR22GC %s reclaimPayloadB=%d reclaimFileB=%d", phase, g.ReclaimablePayloadBytes, g.ReclaimableDiskBytes)
	})
}

func lr22Signed(t *testing.T, l *repLab, k string) {
	t.Helper()
	server, signer := newTestServerAndSignerFor(t, l.s)
	var picked atomic.Int64
	server.researchReplay = func(_ context.Context, _, _ string, m *servedManifest) (objectReader, error) {
		man := m.manifest()
		r, e := l.s.repOpenReader(man, byteRange{start: 0, end: man.TotalLength - 1})
		if r != nil && e == nil {
			picked.Add(1)
		}
		return r, e
	}
	ts := httptest.NewServer(server)
	defer ts.Close()
	for _, tc := range []struct {
		key    string
		status int
	}{{k, 200}, {"r000", 404}} {
		r := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b/"+tc.key, nil, nil)
		data, e := io.ReadAll(r.Body)
		r.Body.Close()
		if e != nil || r.StatusCode != tc.status {
			t.Fatalf("GET %s=%d %v", tc.key, r.StatusCode, e)
		}
		if tc.status == 200 && (!bytes.Equal(data, l.want[k]) || r.Header.Get("Content-Length") != fmt.Sprint(len(data))) {
			t.Fatal("signed retained bytes/length changed")
		}
		if tc.status == 200 {
			t.Logf("LR22SIGNED key=%s sha256=%x n=%d", k, sha256.Sum256(data), len(data))
		}
	}
	if picked.Load() != 1 {
		t.Fatal("signed retained request did not use the Merkle representation")
	}
}

func TestLR22Cleanup(t *testing.T) {
	p := lr21GitFixture(t, 1, os.Getenv("LR21_CORPUS"))
	base := newRepLab(t, repModePrefer)
	for i, raw := range p {
		base.put(fmt.Sprintf("r%03d", i), raw)
	}
	last := len(p) - 1
	key := fmt.Sprintf("r%03d", last)
	lr22Stage(t, base, "before-prune")
	for i := range last {
		k := fmt.Sprintf("r%03d", i)
		if e := base.s.DeleteObject("b", k); e != nil {
			t.Fatal(e)
		}
		delete(base.want, k)
	}
	base.offline(func() {
		zero := 0
		for i := range last {
			if _, e := pruneHistoryStore(base.dir, historyPruneOptions{Bucket: "b", Key: fmt.Sprintf("r%03d", i), KeepLast: &zero}, true); e != nil {
				t.Fatal(e)
			}
		}
	})
	lr22GC(t, base, "baseline")
	baseAlloc := lr22Stage(t, base, "after-prune-and-gc")
	base.close()
	for _, maxLive := range []int{defaultRepackMaxLivePercent, 100} {
		for _, resect := range []bool{false, true} {
			t.Run(fmt.Sprintf("threshold%d/resection=%t", maxLive, resect), func(t *testing.T) {
				dir := filepath.Join(t.TempDir(), "clone")
				if err := lr22Clone(base.dir, dir); err != nil {
					t.Fatal(err)
				}
				l := &repLab{t: t, dir: dir, mode: repModePrefer, want: map[string][]byte{key: p[last]}}
				l.open()
				defer l.close()
				startAlloc := lr22Stage(t, l, "same-clone")
				t.Logf("LR22CLONE allocationDeltaB=%d", startAlloc-baseAlloc)
				_, man := l.manifest(key)
				m, e := scanMerkle(bytes.NewReader(p[last]), int64(len(p[last])))
				if e != nil {
					t.Fatal(e)
				}
				old := lr21ReadRoot(t, l, key, p[last], m)
				expected := old.root.Rep
				if resect {
					start := time.Now()
					root, n := lr21Resect(t, l.s, man, old.root)
					expected = root.Rep
					if expected == old.root.Rep {
						t.Fatal("resection did not replace root recipe")
					}
					t.Logf("LR22RESECTION wireB=%d ns=%d", n, time.Since(start).Nanoseconds())
				}
				lr22Stage(t, l, "after-publication")
				lr22GC(t, l, "after-publication")
				beforeRepack := lr22Stage(t, l, "before-repack")
				l.offline(func() {
					start := time.Now()
					r, e := repackStore(l.dir, repackOptions{MaxLivePercent: maxLive, TargetBytes: defaultPackTargetBytes, Compress: true})
					if e != nil || !r.LiveSetOK || len(r.Quarantined) != 0 {
						t.Fatalf("repack %+v %v", r, e)
					}
					t.Logf("LR22REPACK selected=%d rewritten=%d deleted=%d copied=%d decodedReadB=%d packWriteB=%d packDeleteB=%d fileReclaimB=%d ns=%d", r.PacksSelected, r.PacksRewritten, r.PacksDeleted, r.RecordsCopied, r.BytesRead, r.BytesWritten, r.BytesDeleted, r.BytesReclaimed, time.Since(start).Nanoseconds())
				})
				finalAlloc := lr22Stage(t, l, "after-repack")
				t.Logf("LR22DELTA fromCloneB=%d justRepackB=%d", startAlloc-finalAlloc, beforeRepack-finalAlloc)
				end := lr21ReadRoot(t, l, key, p[last], m)
				if end.root.Rep != expected {
					t.Fatal("expected root lost after repack/reopen")
				}
				l.exact("repack re-open")
				lr22Signed(t, l, key)
			})
		}
	}
}
