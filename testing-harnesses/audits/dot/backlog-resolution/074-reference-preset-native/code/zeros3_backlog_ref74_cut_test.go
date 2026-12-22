package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func TestBacklogRef74PublicationCut(t *testing.T) {
	corpus := os.Getenv("ZEROS3_REF74_LIFECYCLE")
	if corpus == "" {
		t.Fatal("supply cert-manager corpus")
	}
	oldOn, oldSeg := packRefPresetOn, smallObjectSegments
	packRefPresetOn = true
	smallObjectSegments = false
	defer func() { packRefPresetOn, smallObjectSegments = oldOn, oldSeg }()
	var files []string
	e := filepath.WalkDir(corpus, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.IsDir() {
			files = append(files, p)
		}
		return nil
	})
	mustOK(t, e)
	slices.Sort(files)
	objs := map[string][]byte{}
	for i, p := range files {
		b, e := os.ReadFile(p)
		mustOK(t, e)
		if len(b) > 0 {
			objs[fmt.Sprintf("k%04d", i)] = b
		}
	}
	if cut := os.Getenv("ZEROS3_REF74_CUT"); cut != "" {
		s, e := OpenStore(os.Getenv("ZEROS3_REF74_CUT_STORE"))
		mustOK(t, e)
		seen := map[[32]byte]bool{}
		var batch []compactCandidate
		for _, key := range df132Keys(objs) {
			_, m, e := s.HeadObject("b", key)
			mustOK(t, e)
			for _, c := range m.Chunks {
				sum, e := decodeHexSHA256(c.SHA256)
				mustOK(t, e)
				if !seen[sum] {
					seen[sum] = true
					batch = append(batch, compactCandidate{sum: sum, size: c.Length})
				}
			}
		}
		p, es, e := s.stagePack(tierHot, batch, s.casRead, func(_ compactCandidate, e error) error { return e }, newPackCompressor())
		mustOK(t, e)
		if !slices.ContainsFunc(es, func(e packEntry) bool { return e.codec == packCodecRefPreset }) {
			t.Fatal("expected newly encoded anchor page")
		}
		testHook = func(p string) {
			if p == cut {
				syscall.Kill(os.Getpid(), syscall.SIGKILL)
			}
		}
		_, e = s.publishPack(tierHot, p, es)
		t.Fatalf("missed publication cut %s %v", cut, e)
	}
	for _, cut := range []string{hookPackBeforePublish, hookPackAfterRename} {
		t.Run(cut, func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			mustOK(t, e)
			b5PutAll(t, s, objs)
			mustOK(t, s.Close())
			child := exec.Command(os.Args[0], "-test.run=^TestBacklogRef74PublicationCut$")
			child.Env = append(os.Environ(), "ZEROS3_REF74_CUT="+cut, "ZEROS3_REF74_CUT_STORE="+dir)
			out, e := child.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(e, &exit) || exit.Sys().(syscall.WaitStatus).Signal() != syscall.SIGKILL {
				t.Fatalf("no expected child kill at %s %v %s", cut, e, out)
			}
			s, e = OpenStore(dir)
			mustOK(t, e)
			b5CheckAll(t, s, objs)
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatalf("verify after publication cut %v %+v", e, v.Issues)
			}
			found := false
			for _, p := range s.packSnap().packs {
				if _, es, e := loadPackFile(p.path); e == nil && slices.ContainsFunc(es, func(e packEntry) bool { return e.codec == packCodecRefPreset }) {
					found = true
				}
			}
			if cut == hookPackAfterRename && !found {
				t.Fatal("renamed preset pack absent")
			}
			if found && !slices.Contains(s.formatSnapshot().Features, packRefPresetFeature) {
				t.Fatal("new page before feature fence")
			}
			mustOK(t, s.Close())
		})
	}
}
