package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

func lr8Actual(t *testing.T, dir string, model *lr8Disk) (wire, blocks int64) {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != len(model.files) {
		t.Fatalf("actual directory membership %d versus %d: %v", len(files), len(model.files), err)
	}
	for _, f := range files {
		path := filepath.Join(dir, f.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		id := sha256.Sum256(body)
		if f.Name() != hex.EncodeToString(id[:]) || !bytes.Equal(model.files[id], body) {
			t.Fatal("actual file did not match model", f.Name())
		}
		fi, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		wire += fi.Size()
		blocks += fi.Sys().(*syscall.Stat_t).Blocks * 512
	}
	return
}

func TestLR8Actual(t *testing.T) {
	fmt.Println("DISK,family,layout,wire,actualBlocks,modelPhysical,files")
	for _, name := range []string{"python", "kube"} {
		var versions []lr8Rows
		for rev := range 3 {
			versions = append(versions, lr8Read(t, fmt.Sprintf("%s-%d", name, rev)))
		}
		t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
		s, err := openStoreWithFeatures(t.TempDir(), true, true, false, false, false, storeResearch{binary: true, multipartPages: true})
		if err != nil {
			t.Fatal(err)
		}
		model := &lr8Disk{files: map[[32]byte][]byte{}}
		for _, v := range versions {
			raw := make([]chunkRef, len(v.ref))
			for i, r := range v.ref {
				raw[i] = chunkRef{SHA256: hex.EncodeToString(r.h[:]), Length: int64(r.n)}
			}
			expect := lr8Write(t, model, v.ref, lr8Modes[2])
			id, err := s.writeJournalPartPages(raw, int64(v.size))
			if err != nil || id != hex.EncodeToString(expect.id[:]) {
				t.Fatalf("native root differs %s (%v)", id, err)
			}
			loaded, err := s.multipartPageRefs(id, nil, int64(v.size))
			if err != nil || !slices.Equal(raw, loaded) {
				t.Fatal("native replay did not return exact rows", err)
			}
		}
		s.Close()
		wire, allocated := lr8Actual(t, filepath.Join(s.root, "journal", journalPartPagesDir), model)
		fmt.Printf("DISK,%s,fixed1024,%d,%d,%d,%d\n", name, wire, allocated, model.physical, len(model.files))
		for _, mode := range []lr8Mode{lr8Modes[1], lr8Modes[3], lr8Modes[4], lr8Modes[5]} {
			d := &lr8Disk{files: map[[32]byte][]byte{}}
			dir := t.TempDir()
			for _, v := range versions {
				lr8Write(t, d, v.ref, mode)
			}
			for id, body := range d.files {
				name := hex.EncodeToString(id[:])
				if err := os.WriteFile(filepath.Join(dir, name), body, 0600); err != nil {
					t.Fatal(err)
				}
			}
			wire, allocated := lr8Actual(t, dir, d)
			fmt.Printf("DISK,%s,%s,%d,%d,%d,%d\n", name, mode.name, wire, allocated, d.physical, len(d.files))
		}
	}
}

func TestLR8Caps(t *testing.T) {
	fmt.Println("CAP,family,layout,maxRows,files,physical,coldP95,worst,samples")
	for _, name := range []string{"go", "python", "kube"} {
		var versions []lr8Rows
		for rev := range 3 {
			versions = append(versions, lr8Read(t, fmt.Sprintf("%s-%d", name, rev)))
		}
		for _, maxRows := range []int{512, 768} {
			for _, mode := range lr8Modes[3:] {
				d := &lr8Disk{files: map[[32]byte][]byte{}}
				var all []int
				var worst int
				for _, v := range versions {
					r := lr8WriteCuts(t, d, v.ref, mode, lr8CutAt(v.ref, mode, maxRows))
					all = append(all, lr8Verify(t, r, mode, v.ref)...)
					lo := 0
					for _, end := range r.cuts {
						worst = max(worst, r.rootByte+8+36*(end-lo))
						lo = end
					}
				}
				slices.Sort(all)
				p95 := all[(len(all)*95+99)/100-1]
				fmt.Printf("CAP,%s,%s,%d,%d,%d,%d,%d,%d\n", name, mode.name, maxRows, len(d.files), d.physical, p95, worst, len(all))
			}
		}
	}
}
