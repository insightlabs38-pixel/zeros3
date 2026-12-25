package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

func (t *FileTree) stockApply827(op *FileTreeOp) error {
	mode, a := uint32(0), FileTreeAttr{UID: op.UID, GID: op.GID}
	if op.Mode != "" {
		m, err := strconv.ParseUint(op.Mode, 8, 12)
		if err != nil {
			return ftErr(op.Op, op.Path, fmt.Errorf("mode %q is not octal", op.Mode))
		}
		mode = uint32(m)
		a.Mode = &mode
	}
	if op.Mtime != "" {
		m, err := time.Parse(time.RFC3339Nano, op.Mtime)
		if err != nil {
			return ftErr(op.Op, op.Path, err)
		}
		a.Mtime = &m
	}
	or := func(d uint32) uint32 {
		if a.Mode != nil {
			return mode
		}
		return d
	}
	edit := func(flag int, fn func(f *FileTreeFile) error) error {
		f, err := t.OpenFile(op.Path, flag, or(0o644))
		if err != nil {
			return err
		}
		return errors.Join(fn(f), f.Close())
	}
	switch op.Op {
	case "mkdir":
		if op.All {
			return t.MkdirAll(op.Path, or(0o755))
		}
		return t.Mkdir(op.Path, or(0o755))
	case "write", "append":
		src := op.src
		switch {
		case src != nil:
		case op.File != "":
			f, err := os.Open(op.File)
			if err != nil {
				return err
			}
			defer f.Close()
			src = f
		case op.Text != nil:
			src = strings.NewReader(*op.Text)
		default:
			src = bytes.NewReader(op.Data)
		}
		return edit(os.O_RDWR|os.O_CREATE, func(f *FileTreeFile) error {
			buf, at := make([]byte, 1<<20), op.Offset
			if op.Op == "append" {
				i, err := f.Stat()
				if err != nil {
					return err
				}
				at = i.Size
			}
			for {
				n, err := io.ReadFull(src, buf)
				if _, werr := f.WriteAt(buf[:n], at); werr != nil {
					return werr
				}
				at += int64(n)
				if err == io.EOF || err == io.ErrUnexpectedEOF {
					return nil
				}
				if err != nil {
					return err
				}
			}
		})
	case "truncate":
		if op.Size == nil {
			return ftErr("truncate", op.Path, errors.New("needs a size"))
		}
		return edit(os.O_RDWR|os.O_CREATE, func(f *FileTreeFile) error { return f.Truncate(*op.Size) })
	case "punch":
		return edit(os.O_RDWR, func(f *FileTreeFile) error { return f.Punch(op.Offset, op.Length) })
	case "rename":
		return t.Rename(op.Path, op.To)
	case "remove":
		if op.All {
			return t.RemoveAll(op.Path)
		}
		return t.Remove(op.Path)
	case "link":
		return t.Link(op.Path, op.To)
	case "symlink":
		return t.Symlink(op.Target, op.Path)
	case "clone":
		return t.Clone(op.Path, op.To)
	case "setattr":
		return t.SetAttr(op.Path, a)
	}
	return fmt.Errorf("tree: unknown operation %q", op.Op)
}

func cpu827() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

type receipt827 struct {
	info   []FileTreeInfo
	hashes map[string][32]byte
}

func receiptTree827(s *Store, root *FileTreeRoot) (receipt827, error) {
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	if e != nil {
		return receipt827{}, e
	}
	defer rd.Close()
	r := receipt827{hashes: map[string][32]byte{}}
	e = rd.Walk("", func(i FileTreeInfo) error {
		r.info = append(r.info, i)
		if i.Type != 0 {
			return nil
		}
		f, e := rd.Open(i.Path)
		if e != nil {
			return e
		}
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, i.Size))
		if e != nil || n != i.Size {
			return fmt.Errorf("read %s %v", i.Path, e)
		}
		r.hashes[i.Path] = [32]byte(h.Sum(nil))
		return nil
	})
	return r, e
}
func TestBacklogTreeApply827(t *testing.T) {
	oldClock := ftNow
	defer func() { ftNow = oldClock }()
	fixed := time.Unix(1700000000, 427).UTC()
	ftNow = func() time.Time { return fixed }
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_827_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 4<<20 {
		t.Fatal(e)
	}
	root := t.TempDir()
	host := filepath.Join(root, "owned-input")
	if e = os.WriteFile(host, raw[:12345], 0600); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(filepath.Join(root, "store"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	run := func(n, rep, mode int, variant string) (receipt827, error) {
		w, e := s.fileTreeNew()
		if e != nil {
			return receipt827{}, e
		}
		defer w.Close()
		apply := w.stockApply827
		if mode == 1 {
			apply = w.Apply
		}
		var ops []FileTreeOp
		if variant == "mixed" {
			text := string(raw[42:432])
			empty := ""
			prefer := "text-selected"
			ops = []FileTreeOp{{Op: "mkdir", Path: "d", Mode: "0750"}, {Op: "write", Path: "d/body", Data: bytes.Clone(raw[:1<<20])}, {Op: "append", Path: "d/body", Data: bytes.Clone(raw[1<<20 : (2<<20)+17])}, {Op: "write", Path: "d/text", Text: &text}, {Op: "append", Path: "d/text", Text: &empty}, {Op: "write", Path: "d/host", File: host, Data: []byte("ignored")}, {Op: "write", Path: "d/stream", src: bytes.NewReader(raw[243 : 243+8192]), Text: &prefer}, {Op: "write", Path: "d/priority", Text: &prefer, Data: []byte("ignored")}, {Op: "write", Path: "d/empty", Data: nil}, {Op: "write", Path: "d/body", Offset: 4096, Data: bytes.Clone(raw[3<<20 : (3<<20)+4096])}}
		} else {
			ops = append(ops, FileTreeOp{Op: "mkdir", Path: "d"})
			for j := 0; j < 64; j++ {
				at := (j * 8191) % (len(raw) - n)
				b := bytes.Clone(raw[at : at+n])
				if j%3 == 0 {
					str := string(b)
					ops = append(ops, FileTreeOp{Op: "append", Path: fmt.Sprintf("d/%02d", j%8), Text: &str})
				} else {
					ops = append(ops, FileTreeOp{Op: "write", Path: fmt.Sprintf("d/%02d", j%8), Offset: int64((j / 8) * n), Data: b})
				}
			}
		}
		runtime.GC()
		var a, b runtime.MemStats
		runtime.ReadMemStats(&a)
		at := time.Now()
		cpu := cpu827()
		for i := range ops {
			if e = apply(&ops[i]); e != nil {
				return receipt827{}, e
			}
		}
		elapsed, used := time.Since(at), cpu827()-cpu
		runtime.ReadMemStats(&b)
		// Native stage must own bytes independently of caller's inline Data.
		for i := range ops {
			if len(ops[i].Data) > 0 {
				ops[i].Data[0] ^= 0xff
			}
		}
		r, e := w.Commit()
		if e != nil {
			return receipt827{}, e
		}
		rct, e := receiptTree827(s, r)
		if e != nil {
			return receipt827{}, e
		}
		t.Logf("tree827 variant=%s n=%d rep=%d mode=%d ops=%d alloc=%d allocs=%d cpu=%s wall=%s", variant, n, rep, mode, len(ops), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, used, elapsed)
		return rct, nil
	}
	for _, n := range []int{1, 4096, 65536} {
		for rep := 0; rep < 4 && (rep == 0 || os.Getenv("ZEROS3_827_RACE_SMALL") == ""); rep++ {
			var oracle [2]receipt827
			for j := 0; j < 2; j++ {
				m := (j + rep) % 2
				oracle[m], e = run(n, rep, m, "memory")
				if e != nil {
					t.Fatal(e)
				}
			}
			if !reflect.DeepEqual(oracle[0], oracle[1]) {
				t.Fatal("exact native small writes", n, rep)
			}
		}
	}
	for rep := 0; rep < 2 && (rep == 0 || os.Getenv("ZEROS3_827_RACE_SMALL") == ""); rep++ {
		var oracle [2]receipt827
		for j := 0; j < 2; j++ {
			m := (j + rep) % 2
			oracle[m], e = run(0, rep, m, "mixed")
			if e != nil {
				t.Fatal(e)
			}
		}
		if !reflect.DeepEqual(oracle[0], oracle[1]) {
			t.Fatal("exact native mixed sources")
		}
	}
	// Actual owned error control: preserve empty write with invalid offset and no commit on failure.
	var errs [2]string
	for m := 0; m < 2; m++ {
		w, e := s.fileTreeNew()
		if e != nil {
			t.Fatal(e)
		}
		op := &FileTreeOp{Op: "write", Path: "empty", Offset: -1}
		if m == 0 {
			e = w.stockApply827(op)
		} else {
			e = w.Apply(op)
		}
		if e == nil {
			t.Fatal("negative offset admitted")
		}
		errs[m] = e.Error()
		w.Close()
	}
	if errs[0] != errs[1] {
		t.Fatal("exact error", errs)
	}
	// Pinned old native reader survives new writer edits with original content.
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Apply(&FileTreeOp{Op: "write", Path: "body", Data: raw[:65536]}); e != nil {
		t.Fatal(e)
	}
	old, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	oldReceipt, e := receiptTree827(s, old)
	if e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 16; i++ {
			r, e := receiptTree827(s, old)
			if e != nil || !reflect.DeepEqual(r, oldReceipt) {
				t.Error("pinned original", e)
				return
			}
		}
	}()
	for i := 0; i < 16; i++ {
		if e = w.Apply(&FileTreeOp{Op: "write", Path: "body", Offset: int64(i * 1024), Data: raw[90000:91024]}); e != nil {
			t.Fatal(e)
		}
	}
	if _, e = w.Commit(); e != nil {
		t.Fatal(e)
	}
	wg.Wait()
	w.Close()
	if p, e := s.Verify(true); e != nil || !p.OK() {
		t.Fatal(e, p.Issues)
	}
}
