package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type mb274 struct{ files, bytes int64 }

func storage274(t *testing.T, d string) mb274 {
	t.Helper()
	var a mb274
	e := filepath.WalkDir(d, func(path string, de fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if de.IsDir() {
			return nil
		}
		rel, e := filepath.Rel(d, path)
		if e != nil {
			return e
		}
		part := strings.Split(rel, string(filepath.Separator))[0]
		if part != "packs" && part != "segments" && part != "manifests" && part != "chunks" {
			return nil
		}
		inf, e := de.Info()
		if e != nil {
			return e
		}
		x, ok := inf.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("expected ext4 st_blocks")
		}
		a.files++
		a.bytes += 512 * x.Blocks
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	return a
}
func bytes274(i int) []byte {
	n := 48<<10 + (i%8)*(4<<10)
	d := make([]byte, n)
	r := rand.New(rand.NewPCG(uint64(i+41887), 899))
	for j := range d {
		d[j] = byte(r.Uint32())
	}
	return d
}
func TestMA274ExpiryConfirmation(t *testing.T) {
	original := segTargetBytes
	defer func() { segTargetBytes = original }()
	const N = 405
	for caseID := range 3 {
		for _, target := range []int64{1 << 20, 4 << 20, 32 << 20} {
			segTargetBytes = target
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			started := time.Now()
			kept := make([]bool, N)
			for i := range N {
				if caseID == 1 {
					kept[i] = i%5 == 0
				} else {
					kept[i] = i >= N*4/5
				}
			}
			if caseID == 2 {
				for j := range 13 {
					kept[(j*23+7)%(N*4/5)] = true
					kept[N*4/5+j*3] = false
				}
			}
			keep := func(i int) bool { return kept[i] }
			for i := range N {
				body := bytes274(i)
				ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
				if e != nil || ing.seg == nil {
					t.Fatal("native path not used", i, e)
				}
				k := fmt.Sprintf("key-%04d", i)
				ent, e := s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
				if e != nil || ent == nil || ent.size != int64(len(body)) {
					t.Fatal(i, e)
				}
			}
			writeNs := time.Since(started).Nanoseconds()
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			before := storage274(t, root)
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			for i := range N {
				if !keep(i) {
					if e = s.DeleteObject("b", fmt.Sprintf("key-%04d", i)); e != nil {
						t.Fatal(i, e)
					}
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			zero := 0
			pr, e := pruneHistoryStore(root, historyPruneOptions{Bucket: "b", KeepLast: &zero}, true)
			if e != nil || pr.VersionsPruned != N*4/5 {
				t.Fatal("expire", pr, e)
			}
			gc, e := gcCollect(root, true)
			if e != nil || !gc.LiveSetOK || gc.CurrentRootCount != N/5 || gc.HistoricalRootCount != 0 {
				t.Fatal("collect", gc, e)
			}
			after := storage274(t, root)
			rp, e := repackStore(root, repackOptions{TargetBytes: 4 << 20, MaxLivePercent: 60})
			if e != nil || !rp.LiveSetOK {
				t.Fatal(rp, e)
			}
			final := storage274(t, root)
			s, e = OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			sample := 0
			for i := range N {
				if !keep(i) {
					continue
				}
				en, sm, e := s.headServed("b", fmt.Sprintf("key-%04d", i))
				expected := bytes274(i)
				if e != nil || en.size != int64(len(expected)) || sm.man.ObjectSHA256 != fmt.Sprintf("%x", sha256.Sum256(expected)) {
					t.Fatal(i, e)
				}
				rr := s.openServedReader(sm, byteRange{start: 11, end: 4106})
				buf := []byte{}
				for len(buf) < 4096 {
					got, e := rr.next()
					if e != nil {
						rr.close()
						t.Fatal(i, e)
					}
					buf = append(buf, got...)
				}
				rr.close()
				if !bytes.Equal(buf, expected[11:4107]) {
					t.Fatal("range changed", i)
				}
				sample++
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal(v, e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			fmt.Printf("MA274 %d %d %d %d %d %d %d %d %d %d %d\n", caseID, target, before.files, before.bytes, after.files, after.bytes, final.files, final.bytes, rp.BytesWritten, writeNs, sample)
		}
	}
}
