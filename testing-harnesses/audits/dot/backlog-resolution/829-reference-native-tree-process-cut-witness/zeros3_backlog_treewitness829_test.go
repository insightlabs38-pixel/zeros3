package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type treeRecord829 struct {
	Seq  uint64
	When int64
	Op   FileTreeOp
}

func frame829(r treeRecord829) []byte {
	p, e := json.Marshal(r)
	if e != nil {
		panic(e)
	}
	b := binary.LittleEndian.AppendUint32(nil, uint32(len(p)))
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(p, castagnoliTable))
	return append(b, p...)
}
func read829(raw, head []byte) ([]treeRecord829, error) {
	if len(raw) < len(head) || !bytes.Equal(raw[:len(head)], head) {
		return nil, fmt.Errorf("base identity")
	}
	raw = raw[len(head):]
	var out []treeRecord829
	for len(raw) > 0 {
		if len(raw) < 8 {
			return nil, io.ErrUnexpectedEOF
		}
		n := int(binary.LittleEndian.Uint32(raw))
		crc := binary.LittleEndian.Uint32(raw[4:])
		raw = raw[8:]
		if n < 1 || n > 1<<20 || n > len(raw) {
			return nil, io.ErrUnexpectedEOF
		}
		if crc32.Checksum(raw[:n], castagnoliTable) != crc {
			return nil, fmt.Errorf("record checksum")
		}
		var rec treeRecord829
		if e := json.Unmarshal(raw[:n], &rec); e != nil {
			return nil, e
		}
		if rec.Seq != uint64(len(out)+1) || rec.Op.File != "" || rec.Op.src != nil {
			return nil, fmt.Errorf("sequence/payload")
		}
		out = append(out, rec)
		raw = raw[n:]
	}
	return out, nil
}
func cloneStore829(t *testing.T, src, dst string) {
	t.Helper()
	if e := os.CopyFS(dst, os.DirFS(src)); e != nil {
		t.Fatal("clone exact closed store", e)
	}
}

type treeReceipt829 struct {
	info   []FileTreeInfo
	hashes map[string][32]byte
}

func capture829(t *testing.T, s *Store, r *FileTreeRoot) treeReceipt829 {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	out := treeReceipt829{hashes: map[string][32]byte{}}
	if e = rd.Walk("", func(i FileTreeInfo) error {
		out.info = append(out.info, i)
		if !i.IsDir() && i.Type == 0 {
			h, e := rd.Open(i.Path)
			if e != nil {
				return e
			}
			hash := sha256.New()
			n, e := io.Copy(hash, io.NewSectionReader(h, 0, i.Size))
			if e != nil || n != i.Size {
				return fmt.Errorf("file read %s %v", i.Path, e)
			}
			out.hashes[i.Path] = [32]byte(hash.Sum(nil))
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	return out
}

type witness829 struct {
	Tree               string
	BaseGen, TargetGen uint64
	Base, Target       [32]byte
	FinalTime          int64
	LogSHA             [32]byte
	Count              uint64
}

func writeDurable829(path string, b []byte) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e == nil {
		e = ce
	}
	if e == nil {
		e = syncDir(filepath.Dir(path))
	}
	return e
}
func applyWitness829(t *testing.T, w *FileTree, rows []treeRecord829) {
	t.Helper()
	for _, rec := range rows {
		tm := time.Unix(0, rec.When).UTC()
		ftNow = func() time.Time { return tm }
		if e := w.Apply(&rec.Op); e != nil {
			t.Fatal(rec.Seq, rec.Op.Op, e)
		}
	}
}
func decodeWitness829(t *testing.T, dir string) (w witness829, head []byte, rows []treeRecord829) {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(dir, "expected.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &w); e != nil {
		t.Fatal(e)
	}
	log, e := os.ReadFile(filepath.Join(dir, "redo.log"))
	if e != nil || sha256.Sum256(log) != w.LogSHA {
		t.Fatal("owned log identity", e)
	}
	head = append([]byte("TREE829\x00"+w.Tree), w.Base[:]...)
	rows, e = read829(log, head)
	if e != nil || uint64(len(rows)) != w.Count {
		t.Fatal("complete log", e)
	}
	return
}
func TestBacklogTreeWitness829Child(t *testing.T) {
	mode := os.Getenv("ZEROS3_829_CUT")
	if mode == "" {
		t.Skip("subprocess only")
	}
	dir := os.Getenv("ZEROS3_829_DIR")
	w, _, rows := decodeWitness829(t, dir)
	s, e := OpenStore(filepath.Join(dir, "store"))
	if e != nil {
		t.Fatal(e)
	}
	root, e := s.FileTreeRootAt(w.Tree, 0)
	if e != nil || root.Gen != w.BaseGen || root.Commitment() != w.Base {
		t.Fatal("exact pre-cut base", e)
	}
	wr, e := s.FileTreeOpen(w.Tree, w.BaseGen)
	if e != nil {
		t.Fatal(e)
	}
	applyWitness829(t, wr, rows)
	if mode == "before-intent" {
		fmt.Println("controlled cut before-intent")
		os.Exit(0)
	}
	payload, e := json.Marshal(w)
	if e != nil {
		t.Fatal(e)
	}
	if e = writeDurable829(filepath.Join(dir, "intent.json"), payload); e != nil {
		t.Fatal(e)
	}
	if mode == "intent-before-root" {
		fmt.Println("controlled cut intent-before-root")
		os.Exit(0)
	}
	if mode != "published-with-log" {
		t.Fatal("unknown cut")
	}
	tm := time.Unix(0, w.FinalTime).UTC()
	ftNow = func() time.Time { return tm }
	got, e := wr.Commit()
	if e != nil || got.Gen != w.TargetGen || got.Commitment() != w.Target {
		t.Fatal("exact native committed target", e)
	}
	fmt.Println("controlled cut published-with-log")
	os.Exit(0)
}
func TestBacklogTreeWitness829(t *testing.T) {
	orig := ftNow
	defer func() { ftNow = orig }()
	baseTime := time.Unix(1700000000, 829).UTC()
	ftNow = func() time.Time { return baseTime }
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_829_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	baseDir := filepath.Join(root, "base")
	s, e := OpenStore(baseDir)
	if e != nil {
		t.Fatal(e)
	}
	wr, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	if e = wr.Apply(&FileTreeOp{Op: "write", Path: "body", Data: raw[:32768], Mode: "0600"}); e != nil {
		t.Fatal(e)
	}
	base, e := wr.Commit()
	if e != nil {
		t.Fatal(e)
	}
	wr.Close()
	baseInfo := capture829(t, s, base)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	size := int64(48000)
	ops := []FileTreeOp{{Op: "append", Path: "body", Data: raw[61440:65536]}, {Op: "link", Path: "body", To: "alias"}, {Op: "rename", Path: "body", To: "renamed"}, {Op: "clone", Path: "renamed", To: "clone"}, {Op: "truncate", Path: "clone", Size: &size}, {Op: "punch", Path: "clone", Offset: 2048, Length: 8192}, {Op: "symlink", Path: "sym", Target: "renamed"}, {Op: "setattr", Path: "renamed", Mode: "0644", Mtime: baseTime.Add(time.Hour).Format(time.RFC3339Nano)}, {Op: "remove", Path: "alias"}}
	rows := make([]treeRecord829, len(ops))
	for i, op := range ops {
		rows[i] = treeRecord829{uint64(i + 1), baseTime.Add(time.Duration(i+1)*time.Second + time.Duration(i*31)).UnixNano(), op}
	}
	refDir := filepath.Join(root, "oracle")
	cloneStore829(t, baseDir, refDir)
	a, e := OpenStore(refDir)
	if e != nil {
		t.Fatal(e)
	}
	aw, e := a.FileTreeOpen(base.Tree, base.Gen)
	if e != nil {
		t.Fatal(e)
	}
	applyWitness829(t, aw, rows)
	tm := baseTime.Add(100 * time.Second)
	ftNow = func() time.Time { return tm }
	target, e := aw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	aw.Close()
	oracle := capture829(t, a, target)
	a.Close()
	w := witness829{Tree: base.Tree, BaseGen: base.Gen, TargetGen: target.Gen, Base: base.Commitment(), Target: target.Commitment(), FinalTime: tm.UnixNano(), Count: uint64(len(rows))}
	log := append([]byte("TREE829\x00"+w.Tree), w.Base[:]...)
	for _, rec := range rows {
		log = append(log, frame829(rec)...)
	}
	w.LogSHA = sha256.Sum256(log)
	payload, e := json.Marshal(w)
	if e != nil {
		t.Fatal(e)
	}
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"before-intent", "intent-before-root", "published-with-log"} {
		t.Run(mode, func(t *testing.T) {
			dir := filepath.Join(root, mode)
			if e = os.Mkdir(dir, 0700); e != nil {
				t.Fatal(e)
			}
			cloneStore829(t, baseDir, filepath.Join(dir, "store"))
			if e = writeDurable829(filepath.Join(dir, "redo.log"), log); e != nil {
				t.Fatal(e)
			}
			// Expected target is a known independent oracle for this reference; a production builder must derive it before publish.
			if e = writeDurable829(filepath.Join(dir, "expected.json"), payload); e != nil {
				t.Fatal(e)
			}
			cmd := exec.Command(exe, "-test.run", "^TestBacklogTreeWitness829Child$", "-test.v")
			cmd.Env = append(os.Environ(), "ZEROS3_829_CUT="+mode, "ZEROS3_829_DIR="+dir)
			out, e := cmd.CombinedOutput()
			if e != nil || !bytes.Contains(out, []byte("controlled cut "+mode)) {
				t.Fatal("subprocess cut", e, string(out))
			}
			q, e := OpenStore(filepath.Join(dir, "store"))
			if e != nil {
				t.Fatal(e)
			}
			defer q.Close()
			got, e := q.FileTreeRootAt(w.Tree, 0)
			if e != nil {
				t.Fatal(e)
			}
			intent, ie := os.ReadFile(filepath.Join(dir, "intent.json"))
			if mode == "before-intent" {
				if !os.IsNotExist(ie) {
					t.Fatal("unexpected pre-intent", ie)
				}
			} else if ie != nil || !bytes.Equal(intent, payload) {
				t.Fatal("exact durable intent", ie)
			}
			replay := 0
			if mode == "published-with-log" {
				if got.Gen != w.TargetGen || got.Commitment() != w.Target || !reflect.DeepEqual(oracle, capture829(t, q, got)) {
					t.Fatal("already published identity")
				}
			} else {
				if got.Gen != w.BaseGen || got.Commitment() != w.Base || !reflect.DeepEqual(baseInfo, capture829(t, q, got)) {
					t.Fatal("uncommitted root changed")
				}
				ww, _, rr := decodeWitness829(t, dir)
				if !reflect.DeepEqual(ww, w) || !reflect.DeepEqual(rr, rows) {
					t.Fatal("log identity on recovery")
				}
				rw, e := q.FileTreeOpen(w.Tree, w.BaseGen)
				if e != nil {
					t.Fatal(e)
				}
				applyWitness829(t, rw, rr)
				ftNow = func() time.Time { return tm }
				got, e = rw.Commit()
				if e != nil {
					t.Fatal(e)
				}
				rw.Close()
				replay = len(rr)
			}
			if got.Gen != w.TargetGen || got.Commitment() != w.Target || !reflect.DeepEqual(oracle, capture829(t, q, got)) {
				t.Fatal("exact recovered root")
			}
			if rep, e := q.Verify(true); e != nil || !rep.OK() {
				t.Fatal(e, rep.Issues)
			}
			if _, e = os.Stat(filepath.Join(dir, "redo.log")); e != nil {
				t.Fatal("reference must not retire log", e)
			}
			t.Logf("tree829 cut=%s replay=%d base=%x target=%x log=%d exact metadata and native deep", mode, replay, w.Base, w.Target, len(log))
		})
	}
}
