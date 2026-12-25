package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func cpu898() time.Duration {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

// Test-only two-pass bounded encoder; precompute report digest even if stage open/write fails.
func tombwrite898(dir string, report *authSimilarityStageReport) error {
	report.Tombstones = uint32(len(report.retired))
	report.LiveObjects = report.Objects - report.Tombstones
	if len(report.retired) == 0 {
		return nil
	}
	if len(report.retired) > authSimilarityMaxTombstones {
		return errAuthSimilarityNeedsRebuild
	}
	scratch := make([]byte, min(64<<10, len(report.retired)*4))
	visit := func(w io.Writer) error {
		for lo := 0; lo < len(report.retired); {
			n := min(len(scratch)/4, len(report.retired)-lo)
			for i, id := range report.retired[lo : lo+n] {
				binary.LittleEndian.PutUint32(scratch[i*4:], id)
			}
			if _, e := w.Write(scratch[:n*4]); e != nil {
				return e
			}
			lo += n
		}
		return nil
	}
	h := sha256.New()
	if e := visit(h); e != nil {
		return e
	}
	report.TombstonesSHA = hex.EncodeToString(h.Sum(nil))
	tmp, e := os.CreateTemp(dir, "zs3-*.tmp")
	if e != nil {
		return e
	}
	name := tmp.Name()
	if e = visit(tmp); e != nil {
		tmp.Close()
		os.Remove(name)
		return e
	}
	if e = tmp.Sync(); e != nil {
		tmp.Close()
		os.Remove(name)
		return e
	}
	if e = tmp.Close(); e != nil {
		os.Remove(name)
		return e
	}
	if e = os.Rename(name, filepath.Join(dir, "tombstones.bin")); e != nil {
		os.Remove(name)
		return e
	}
	return nil
}
func TestBacklogTombWrite898(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_SEAL", "off")
	root := os.Getenv("ZEROS3_BACKLOG_898_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/6a8f18084021014b79f5b379c56c77554baa746e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	must(s.CreateBucket("b"))
	const count = 4096
	wanted := map[string][]byte{}
	for i := 0; i < count; i++ {
		k := fmt.Sprintf("k%05d", i)
		at := i * 977 % (len(raw) - 4096)
		b := raw[at : at+4096]
		done := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
		if e == nil {
			_, e = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{})
		}
		done()
		must(e)
		wanted[k] = b
	}
	initial, e := s.buildAuthSimilarityStage()
	must(e)
	must(s.publishAuthSimilarityStage(filepath.Base(initial.Directory)))
	for i := 0; i < count*3/4; i++ {
		k := fmt.Sprintf("k%05d", i)
		must(s.DeleteObject("b", k))
		delete(wanted, k)
	}
	keep := 0
	pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &keep})
	must(e)
	must(s.ApplyHistoryPrune(&pr))
	next, e := s.refreshAuthSimilarityStage()
	must(e)
	if next.Tombstones == 0 || len(next.retired) == 0 || next.Generation != initial.Generation {
		t.Fatal("actual native refresh tombstones not exercised", initial.Objects, next.Objects, next.Tombstones)
	}
	must(s.publishAuthSimilarityStage(filepath.Base(next.Directory)))
	current, e := s.readAuthSimilarityCurrent()
	must(e)
	if !slices.Equal(next.retired, current.retired) {
		t.Fatal("native tombstone generation reopen")
	}
	native, e := os.ReadFile(filepath.Join(next.Directory, "tombstones.bin"))
	must(e)
	t.Logf("actual898 objects=%d live=%d tombstones=%d bytes=%d digest=%s", next.Objects, next.LiveObjects, next.Tombstones, len(native), next.TombstonesSHA)
	for k, w := range wanted {
		_, sm, e := s.headServed("b", k)
		must(e)
		b, e := s.readServedRange(sm, 0, int64(len(w)))
		must(e)
		if !bytes.Equal(w, b) {
			t.Fatal("actual native source body", k)
		}
	}
	deep, e := s.Verify(true)
	must(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	type lane struct {
		name    string
		ids     []uint32
		objects uint32
	}
	ls := []lane{{"actual", next.retired, next.Objects}, {"small", []uint32{1, 3, 5}, 5}, {"empty", nil, 0}}
	for _, n := range []int{16384, 262144, 1 << 20} {
		ids := make([]uint32, n)
		for i := range ids {
			ids[i] = uint32(2*i + 1)
		}
		ls = append(ls, lane{fmt.Sprint(n), ids, uint32(2 * n)})
	}
	for _, l := range ls {
		t.Run(l.name, func(t *testing.T) {
			var gold []byte
			var sha string
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 2; j++ {
					mode := (j + rep) % 2
					dir := t.TempDir()
					r := authSimilarityStageReport{Objects: l.objects, retired: l.ids}
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at, cpu := time.Now(), cpu898()
					var e error
					if mode == 0 {
						e = writeAuthSimilarityTombstones(dir, &r)
					} else {
						e = tombwrite898(dir, &r)
					}
					must(e)
					used, wall := cpu898()-cpu, time.Since(at)
					runtime.ReadMemStats(&b)
					if len(l.ids) > 0 {
						data, e := os.ReadFile(filepath.Join(dir, "tombstones.bin"))
						must(e)
						if gold == nil {
							gold = data
							sha = r.TombstonesSHA
						}
						if !bytes.Equal(data, gold) || sha != r.TombstonesSHA {
							t.Fatal("exact durable output")
						}
						if l.name == "actual" && !bytes.Equal(data, native) {
							t.Fatal("actual native generation bytes")
						}
					}
					check := r
					check.retired = nil
					must(readAuthSimilarityTombstones(dir, &check))
					if !slices.Equal(check.retired, l.ids) {
						t.Fatal("actual reader exact")
					}
					t.Logf("tomb898 kind=%s rep=%d mode=%d rows=%d alloc=%d calls=%d cpu=%s wall=%s", l.name, rep, mode, len(l.ids), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, used, wall)
				}
			}
		})
	}
	// Error report and staging cleanup parity for non-existent destination and rename collision.
	for _, mode := range []int{0, 1} {
		for _, failure := range []string{"open", "rename"} {
			dir := t.TempDir()
			if failure == "open" {
				dir = filepath.Join(dir, "absent")
			} else {
				must(os.Mkdir(filepath.Join(dir, "tombstones.bin"), 0700))
			}
			r := authSimilarityStageReport{Objects: 6, retired: []uint32{1, 2, 4}}
			var e error
			if mode == 0 {
				e = writeAuthSimilarityTombstones(dir, &r)
			} else {
				e = tombwrite898(dir, &r)
			}
			if e == nil || r.TombstonesSHA == "" || r.LiveObjects != 3 {
				t.Fatal("failure report parity", mode, failure, e)
			}
			if files, _ := filepath.Glob(filepath.Join(dir, "zs3-*.tmp")); len(files) > 0 {
				t.Fatal("unexpected temp residue", files)
			}
		}
	}
}
