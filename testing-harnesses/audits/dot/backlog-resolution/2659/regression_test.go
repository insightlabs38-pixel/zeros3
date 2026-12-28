package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeCRCSeal2659(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if cut := os.Getenv("ZS_CRC_SEAL_CUT_2659"); cut != "" {
		testHook = func(p string) {
			if p == cut {
				os.Exit(73)
			}
		}
		_, e := sealJournalStoreProfile(os.Getenv("ZS_CRC_SEAL_ROOT_2659"), false, false, true, 1)
		must(e)
		t.Fatal("cut not reached")
	}
	oldBinary := "/workspace/scratch/59970b1bf780/zs-old-df235-2659"
	if _, e := os.Stat(oldBinary); e != nil {
		t.Fatal("exact predecessor executable absent", e)
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	root := t.TempDir()
	s, e := OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	for i := 0; i < 1536; i++ {
		at := (i * 257) % 1000000
		_, e := s.PutObject("fixture", fmt.Sprintf("item-%04d", i%768), raw[at:at+4096], "", nil)
		must(e)
		if i == 511 {
			end, seq := s.journalEnd()
			_, e = s.sealJournal(sealOptions{limit: end, limitSeq: int64(seq), min: 1})
			must(e)
		}
	}
	end, _ := s.journalEnd()
	storeID := s.formatSnapshot().StoreID
	logical := make([]byte, end)
	_, e = s.journal.log.ReadAt(logical, 0)
	must(e)
	must(s.Close())
	oldVerify := func(path string, needFeature bool) {
		t.Helper()
		cmd := exec.Command(oldBinary, "verify", "-store", path, "-deep")
		b, e := cmd.CombinedOutput()
		if needFeature {
			if e == nil || !strings.Contains(string(b), journalSealCRCFeature) {
				t.Fatal("predecessor should refuse explicit feature", e, string(b))
			}
		} else if e != nil {
			t.Fatal("predecessor verification", e, string(b))
		}
	}
	oldVerify(root, false)
	copyRoot := func(name string) string {
		path := filepath.Join(t.TempDir(), name)
		cmd := exec.Command("cp", "-a", root, path)
		b, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return path
	}
	check := func(path string, compact bool) {
		t.Helper()
		l, e := openJournalLog(path, storeID)
		must(e)
		got := make([]byte, end)
		_, e = l.ReadAt(got, 0)
		must(e)
		must(l.Close())
		if !bytes.Equal(got, logical) {
			t.Fatal("exact logical visibility bytes")
		}
		ss, e := OpenStore(path)
		must(e)
		defer ss.Close()
		v, e := ss.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
		if compact {
			st := ss.journal.log.st.Load()
			found, legacy := 0, 0
			for _, ref := range st.segs {
				idx, e := ref.index(st.desc.Store)
				must(e)
				for _, entry := range idx {
					if entry.codec == sealCodecCRCFlate {
						found++
					} else if entry.codec == sealCodecFlate {
						legacy++
					}
				}
			}
			if found == 0 || legacy == 0 {
				t.Fatal("mixed codec history", found, legacy)
			}
			t.Logf("actual mixed ordinary sealed blocks original=%d CRC-only=%d exact logical bytes=%d", legacy, found, end)
		}
	}
	for _, cut := range []string{hookSealSegmentStaged, hookSealBeforeDescriptor, hookSealDescriptorPublished} {
		path := copyRoot(cut)
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeCRCSeal2659$")
		cmd.Env = append(os.Environ(), "ZS_CRC_SEAL_ROOT_2659="+path, "ZS_CRC_SEAL_CUT_2659="+cut)
		b, e := cmd.CombinedOutput()
		var ex *exec.ExitError
		if !errors.As(e, &ex) || ex.ExitCode() != 73 {
			t.Fatal("cut", cut, e, string(b))
		}
		oldVerify(path, true)
		check(path, cut == hookSealDescriptorPublished)
		_, e = sealJournalStoreProfile(path, false, false, true, 1)
		must(e)
		check(path, true)
		t.Logf("actual process cut %s native retry exact and old reader fenced", cut)
	}
	candidate := copyRoot("compact")
	rep, e := sealJournalStoreProfile(candidate, false, false, true, 1)
	must(e)
	if rep.Seal.NewSegments == 0 {
		t.Fatal(rep)
	}
	oldVerify(candidate, true)
	check(candidate, true)
	// Compact format rollback is exactly the incumbent unseal logical replay.
	_, e = unsealJournalStore(candidate)
	must(e)
	f, e := readStoreFormat(candidate)
	must(e)
	for _, x := range f.Features {
		if x == journalSealCRCFeature {
			t.Fatal("compact feature left after unseal")
		}
	}
	oldVerify(candidate, false)
	check(candidate, false)
	restored, e := os.ReadFile(filepath.Join(candidate, "journal", "visibility.log"))
	must(e)
	if !bytes.Equal(restored, logical) {
		t.Fatal("exact legacy restored WAL differs")
	}
}
