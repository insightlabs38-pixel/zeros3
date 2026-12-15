package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"testing"
	"time"
)

type ma3670Seeds struct{ Journals map[string]string }

func ma3670JournalHash(t *testing.T, d string) string {
	t.Helper()
	x := sha256.Sum256(journalBytes(t, d))
	return hex.EncodeToString(x[:])
}
func TestMA3670Seed(t *testing.T) {
	useProductionLayout(t)
	root := os.Getenv("MA3670_ROOT")
	if root == "" {
		t.Fatal("fixture root required")
	}
	work, e := os.MkdirTemp(root, "seed-")
	mustOK(t, e)
	defer os.RemoveAll(work)
	out := ma3670Seeds{Journals: map[string]string{}}
	for _, name := range []string{"many", "wide"} {
		d := filepath.Join(work, name)
		s, e := OpenStore(d)
		mustOK(t, e)
		mustOK(t, s.CreateBucket("b"))
		keys, width := 128, 66
		if name == "wide" {
			keys, width = 1, 8192
		}
		for k := 0; k < keys; k++ {
			key := fmt.Sprintf("k/%03d", k)
			for j := 0; j <= width; j++ {
				_, e = s.PutObject("b", key, []byte(fmt.Sprintf("body-%03d-%04d", k, j)), "text/plain", nil)
				mustOK(t, e)
			}
		}
		s.ns.wg.Wait()
		mustOK(t, s.nsPublishNow(1))
		s.ns.wg.Wait()
		mustOK(t, s.Close())
		out.Journals[name] = ma3670JournalHash(t, d)
	}
	b, e := json.Marshal(out)
	mustOK(t, e)
	mustOK(t, os.WriteFile(filepath.Join(work, "seed.json"), b, 0600))
	mustOK(t, os.Rename(work, filepath.Join(root, "fixtures")))
	t.Log("MA3670 seed exact: archived source checkpoint journal hashes recorded")
}
func ma3670Disk(t *testing.T, d string) (logical, allocated int64) {
	t.Helper()
	mustOK(t, filepath.WalkDir(d, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		st, e := d.Info()
		if e != nil {
			return e
		}
		logical += st.Size()
		raw, ok := st.Sys().(*syscall.Stat_t)
		if !ok {
			return fmt.Errorf("missing physical block accounting")
		}
		allocated += raw.Blocks * 512
		return nil
	}))
	return
}
func TestMA3670Run(t *testing.T) {
	useProductionLayout(t)
	root, mode, round := os.Getenv("MA3670_ROOT"), os.Getenv("MA3670_MODE"), os.Getenv("MA3670_ROUND")
	if root == "" || mode == "" || round == "" {
		t.Fatal("fixture root and interleaving labels required")
	}
	base := filepath.Join(root, "fixtures")
	ref, e := os.ReadFile(filepath.Join(base, "seed.json"))
	mustOK(t, e)
	var seeds ma3670Seeds
	mustOK(t, json.Unmarshal(ref, &seeds))
	for _, shape := range []string{"protected", "dense", "wide-cold", "wide-warm"} {
		t.Run(shape, func(t *testing.T) {
			name, nkeys, width, keep := "many", 128, 66, 66
			if shape == "dense" {
				keep = 1
			}
			if shape == "wide-cold" || shape == "wide-warm" {
				name, nkeys, width, keep = "wide", 1, 8192, 8190
			}
			seed := filepath.Join(base, name)
			if ma3670JournalHash(t, seed) != seeds.Journals[name] {
				t.Fatal("seed journal drift")
			}
			d := t.TempDir()
			copyTreeT(t, seed, d)
			beforeLog, beforeDisk := ma3670Disk(t, d)
			s, e := openStoreWith(d, true, true, true)
			mustOK(t, e)
			defer func() {
				if s != nil {
					s.Close()
				}
			}()
			if shape == "wide-warm" {
				_, r := df48Mark(t, s, true)
				if !r.OK() || s.markMemo.Load() == nil {
					t.Fatal("actual warm native mark did not populate memo")
				}
			}
			var a, b, c, beforeOpen, z runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&a)
			start := time.Now()
			res, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
			planNs := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&b)
			mustOK(t, e)
			if res.HistoricalSelected != nkeys*(width-keep) {
				t.Fatal("archive scope does not match paired fixture")
			}
			start = time.Now()
			if shape != "protected" {
				mustOK(t, s.ApplyHistoryPrune(&res))
			}
			applyNs := time.Since(start).Nanoseconds()
			runtime.ReadMemStats(&c)
			mustOK(t, s.Close())
			s = nil
			afterLog, afterDisk := ma3670Disk(t, d)
			if shape == "protected" && ma3670JournalHash(t, d) != seeds.Journals[name] {
				t.Fatal("read-only scenario changed journal")
			}
			runtime.ReadMemStats(&beforeOpen)
			start = time.Now()
			s, e = openStoreWith(d, true, true, true)
			openNs := time.Since(start).Nanoseconds()
			mustOK(t, e)
			runtime.ReadMemStats(&z)
			h := sha256.New()
			emit := func(s string) { io.WriteString(h, fmt.Sprintf("%d:", len(s))); io.WriteString(h, s) }
			for k := 0; k < nkeys; k++ {
				key := fmt.Sprintf("k/%03d", k)
				rows, cur, e := s.ListVersions("b", key)
				mustOK(t, e)
				if cur == nil || len(rows) != keep {
					t.Fatalf("bad reopened count at %s: %d", key, len(rows))
				}
				emit(cur.manifestUUID)
				for _, row := range rows {
					emit(row.versionID)
					emit(row.etag)
					emit(fmt.Sprint(row.seq))
				}
				_, value, e := s.GetObject("b", key)
				mustOK(t, e)
				if string(value) != fmt.Sprintf("body-%03d-%04d", k, width) {
					t.Fatal("current body changed")
				}
				emit(string(value))
			}
			ids := make([]string, 0, len(res.Versions))
			for _, v := range res.Versions {
				ids = append(ids, v.Key+":"+v.VersionID)
			}
			if !sort.SliceIsSorted(ids, func(i, j int) bool {
				a, b := res.Versions[i], res.Versions[j]
				if a.Key != b.Key {
					return a.Key < b.Key
				}
				return a.seq < b.seq
			}) {
				t.Fatal("returned order changed")
			}
			for _, id := range ids {
				emit(id)
			}
			t.Logf("MA3670 exact shape=%s r=%s mode=%s digest=%s plan=%d apply=%d open=%d planAlloc=%d applyAlloc=%d openAlloc=%d logicalDelta=%d diskDelta=%d selected=%d frames=%d", shape, round, mode, hex.EncodeToString(h.Sum(nil)), planNs, applyNs, openNs, b.TotalAlloc-a.TotalAlloc, c.TotalAlloc-b.TotalAlloc, z.TotalAlloc-beforeOpen.TotalAlloc, afterLog-beforeLog, afterDisk-beforeDisk, len(res.Versions), res.JournalFrames)
		})
	}
}
