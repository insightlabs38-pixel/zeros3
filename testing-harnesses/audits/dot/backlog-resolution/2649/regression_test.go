package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogNativeSealedMerge2649(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_MERGE_CUT_2649"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		_, e := sealMergeStore(os.Getenv("ZS_MERGE_ROOT_2649"))
		must(e)
		t.Fatal("process cut not reached")
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	for _, count := range []int{32, 128} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			must(e)
			must(s.CreateBucket("fixture"))
			expected := map[string][]byte{}
			var snap snapshotSummary
			var snapExpected map[string][]byte
			for i := 0; i < count; i++ {
				for j := 0; j < 16; j++ {
					k := fmt.Sprintf("item-%03d", j+(i%8)*16)
					at := ((i*16 + j) * 131) % 1000000
					v := raw[at : at+4096]
					_, e := s.PutObject("fixture", k, v, "", nil)
					must(e)
					expected[k] = v
				}
				if i == count/2 {
					snap, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
					must(e)
					snapExpected = map[string][]byte{}
					for k, v := range expected {
						snapExpected[k] = v
					}
				}
				end, seq := s.journalEnd()
				r, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1})
				must(e)
				if r.NewSegments != 1 {
					t.Fatal("new segment", r)
				}
			}
			end, _ := s.journalEnd()
			storeID := s.formatSnapshot().StoreID
			original := make([]byte, end)
			_, e = s.journal.log.ReadAt(original, 0)
			must(e)
			must(s.Close())
			descriptor := func(path string) *sealDesc {
				t.Helper()
				b, e := os.ReadFile(filepath.Join(path, "journal", journalSealDesc))
				must(e)
				d, e := decodeSealDesc(b)
				must(e)
				return d
			}
			oldDesc := descriptor(root)
			state, e := loadSealState(filepath.Join(root, "journal"), storeID)
			must(e)
			groups := 0
			for i := 0; i < len(state.segs); {
				j, e := sealMergeGroupEnd(state, i, 8)
				must(e)
				if j-i != 8 {
					t.Fatal("actual index budget", i, j)
				}
				groups++
				i = j
			}
			if groups != count/8 {
				t.Fatal("group count", groups)
			}

			checkLogical := func(path string) {
				t.Helper()
				l, e := openJournalLog(path, storeID)
				must(e)
				defer l.Close()
				buf := make([]byte, end)
				n, e := l.ReadAt(buf, 0)
				must(e)
				if int64(n) != end || !bytes.Equal(buf, original) {
					t.Fatal("logical difference")
				}
				d := descriptor(path)
				if d.End != oldDesc.End || d.LastSeq != oldDesc.LastSeq || d.LastCRC != oldDesc.LastCRC || d.HashBlock != oldDesc.HashBlock || !slices.Equal(d.Blocks, oldDesc.Blocks) || !bytes.Equal(d.Tail, oldDesc.Tail) {
					t.Fatal("checkpoint proof differs")
				}
			}
			check := func(path string) {
				t.Helper()
				ss, e := OpenStore(path)
				must(e)
				defer ss.Close()
				for k, v := range expected {
					_, got, e := ss.GetObject("fixture", k)
					must(e)
					if !bytes.Equal(got, v) {
						t.Fatal("current", k)
					}
				}
				for k, v := range snapExpected {
					f, e := ss.SnapshotOpenFile(snap.SnapshotID, k)
					must(e)
					b := make([]byte, len(v))
					n, e := f.ReadAt(b, 0)
					must(e)
					if n != len(v) || !bytes.Equal(b, v) {
						t.Fatal("snap", k)
					}
				}
				v, e := ss.Verify(true)
				must(e)
				if !v.OK() {
					t.Fatal(v.Issues)
				}
			}
			copyStore := func(name string) string {
				dir := filepath.Join(t.TempDir(), name)
				cmd := exec.Command("cp", "-a", root, dir)
				b, e := cmd.CombinedOutput()
				if e != nil {
					t.Fatal(e, string(b))
				}
				return dir
			}
			clone := copyStore("shared")
			lease, e := flockStore(clone, readerLeaseDir, syscall.LOCK_SH, true)
			must(e)
			reader, e := openJournalLog(clone, storeID)
			must(e)
			rep, e := sealMergeStore(clone)
			must(e)
			if rep.SegmentsBefore != count || rep.SegmentsAfter != 1 || !rep.CleanupDeferred {
				t.Fatal("merge receipt", rep)
			}
			for _, m := range oldDesc.Segs {
				if _, e := os.Stat(filepath.Join(clone, "journal", journalHistoryDir, m.name())); e != nil {
					t.Fatal("old reader segment removed early", e)
				}
			}
			oldBytes := make([]byte, end)
			_, e = reader.ReadAt(oldBytes, 0)
			must(e)
			if !bytes.Equal(oldBytes, original) {
				t.Fatal("older reader differs")
			}
			must(reader.Close())
			lease.release()
			checkLogical(clone)
			check(clone)
			_, e = sealMergeStore(clone)
			must(e)
			for _, m := range oldDesc.Segs {
				if _, e := os.Stat(filepath.Join(clone, "journal", journalHistoryDir, m.name())); !os.IsNotExist(e) {
					t.Fatal("eligible old segment survives", m.name(), e)
				}
			}
			t.Logf("actual native merged segments %d→1 copied=%d old=%d new=%d exact older reader and cleanup", count, rep.ReadBytes, rep.OldBytes, rep.NewBytes)
			if count == 32 {
				for _, cut := range []string{hookSealSegmentStaged, hookSealBeforeDescriptor, hookSealDescriptorPublished} {
					path := copyStore(cut)
					cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeSealedMerge2649$")
					cmd.Env = append(os.Environ(), "ZS_MERGE_ROOT_2649="+path, "ZS_MERGE_CUT_2649="+cut)
					out, e := cmd.CombinedOutput()
					var exit *exec.ExitError
					if !errors.As(e, &exit) || exit.ExitCode() != 73 {
						t.Fatal("actual process cut", cut, e, string(out))
					}
					d := descriptor(path)
					want := count
					if cut == hookSealDescriptorPublished {
						want = 1
					}
					if len(d.Segs) != want {
						t.Fatal("crash descriptor", cut, len(d.Segs))
					}
					checkLogical(path)
					check(path)
					_, e = sealMergeStore(path)
					must(e)
					if len(descriptor(path).Segs) != 1 {
						t.Fatal("retry")
					}
					checkLogical(path)
					check(path)
					t.Logf("actual cut %s descriptor segments initially=%d; retry exact", cut, want)
				}
			}
		})
	}

	t.Run("folded", func(t *testing.T) {
		root := t.TempDir()
		s, e := OpenStore(root)
		must(e)
		must(s.CreateBucket("fixture"))
		must(s.KeepVersions("fixture"))
		for epoch := 0; epoch < 4; epoch++ {
			for i := 0; i < 64; i++ {
				at := epoch*65536 + i*4096
				_, e := s.PutObject("fixture", fmt.Sprintf("item-%03d", i), raw[at:at+4096], "", nil)
				must(e)
			}
			keep := 0
			prune, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "fixture", KeepLast: &keep})
			must(e)
			must(s.ApplyHistoryPrune(&prune))
			end, seq := s.journalEnd()
			report, e := s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1, fold: true})
			must(e)
			if report.Fold != nil && report.Fold.Error != "" {
				t.Fatal(report.Fold.Error)
			}
		}
		// Append several ordinary sealed segments after the real native run.
		for i := 0; i < 8; i++ {
			_, e := s.PutObject("fixture", fmt.Sprintf("new-%03d", i), raw[i*8192:i*8192+4096], "", nil)
			must(e)
			end, seq := s.journalEnd()
			_, e = s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1})
			must(e)
		}
		desc := s.journal.log.st.Load().desc
		var runs []sealSegMeta
		for _, m := range desc.Segs {
			if m.Run {
				runs = append(runs, m)
			}
		}
		if len(runs) == 0 {
			t.Fatal("no actual folded run")
		}
		must(s.Close())
		rep, e := sealMergeStore(root)
		must(e)
		if rep.Groups == 0 {
			t.Fatal("no ordinary merge next to actual folded run")
		}
		ss, e := OpenStore(root)
		must(e)
		defer ss.Close()
		after := ss.journal.log.st.Load().desc
		var newRuns []sealSegMeta
		for _, m := range after.Segs {
			if m.Run {
				newRuns = append(newRuns, m)
			}
		}
		if !reflect.DeepEqual(runs, newRuns) {
			t.Fatal("folded run identity changed")
		}
		for i := 0; i < 64; i++ {
			at := 3*65536 + i*4096
			_, got, e := ss.GetObject("fixture", fmt.Sprintf("item-%03d", i))
			must(e)
			if !bytes.Equal(got, raw[at:at+4096]) {
				t.Fatal("folded current", i)
			}
		}
		for i := 0; i < 8; i++ {
			_, got, e := ss.GetObject("fixture", fmt.Sprintf("new-%03d", i))
			must(e)
			if !bytes.Equal(got, raw[i*8192:i*8192+4096]) {
				t.Fatal("ordinary current", i)
			}
		}
		v, e := ss.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		t.Logf("actual folded run identity preserved count=%d ordinary merged groups=%d segments=%d→%d", len(runs), rep.Groups, rep.SegmentsBefore, rep.SegmentsAfter)
	})
}
