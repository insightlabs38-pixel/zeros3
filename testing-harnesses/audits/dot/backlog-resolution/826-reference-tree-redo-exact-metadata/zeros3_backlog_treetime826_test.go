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
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type treeRecord826 struct {
	Seq  uint64
	When int64
	Op   FileTreeOp
}

func frame826(r treeRecord826) []byte {
	p, e := json.Marshal(r)
	if e != nil {
		panic(e)
	}
	b := binary.LittleEndian.AppendUint32(nil, uint32(len(p)))
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(p, castagnoliTable))
	return append(b, p...)
}
func read826(raw, head []byte) ([]treeRecord826, error) {
	if len(raw) < len(head) || !bytes.Equal(raw[:len(head)], head) {
		return nil, fmt.Errorf("base identity")
	}
	raw = raw[len(head):]
	var out []treeRecord826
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
		var rec treeRecord826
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
func cloneStore826(t *testing.T, src, dst string) {
	t.Helper()
	if e := os.CopyFS(dst, os.DirFS(src)); e != nil {
		t.Fatal("clone exact closed store", e)
	}
}

type treeReceipt826 struct {
	info   []FileTreeInfo
	hashes map[string][32]byte
}

func capture826(t *testing.T, s *Store, r *FileTreeRoot) treeReceipt826 {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	out := treeReceipt826{hashes: map[string][32]byte{}}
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
func TestBacklogTreeTime826(t *testing.T) {
	originalClock := ftNow
	defer func() { ftNow = originalClock }()
	baseTime := time.Unix(1700000000, 123).UTC()
	setTime := func(t time.Time) { ftNow = func() time.Time { return t } }
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_826_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	root := t.TempDir()
	baseDir := filepath.Join(root, "base")
	setTime(baseTime)
	s, e := OpenStore(baseDir)
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.fileTreeNew()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Apply(&FileTreeOp{Op: "mkdir", Path: "dir", Mode: "0750"}); e != nil {
		t.Fatal(e)
	}
	if e = w.Apply(&FileTreeOp{Op: "write", Path: "dir/body", Data: bytes.Clone(raw[:65536]), Mode: "0640"}); e != nil {
		t.Fatal(e)
	}
	base, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	baseReceipt := capture826(t, s, base)
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	aDir, bDir := filepath.Join(root, "a"), filepath.Join(root, "b")
	cloneStore826(t, baseDir, aDir)
	cloneStore826(t, baseDir, bDir)
	size := int64(72000)
	uid, gid := uint32(os.Geteuid()), uint32(os.Getegid())
	mtime := baseTime.Add(time.Hour).Format(time.RFC3339Nano)
	ops := []FileTreeOp{
		{Op: "append", Path: "dir/body", Data: bytes.Clone(raw[80000:84100])}, {Op: "write", Path: "dir/body", Offset: 131, Data: bytes.Clone(raw[90000:94096])},
		{Op: "link", Path: "dir/body", To: "dir/alias"}, {Op: "rename", Path: "dir/body", To: "dir/renamed"},
		{Op: "clone", Path: "dir/renamed", To: "dir/clone"}, {Op: "truncate", Path: "dir/clone", Size: &size},
		{Op: "punch", Path: "dir/clone", Offset: 2048, Length: 8192}, {Op: "symlink", Path: "dir/link", Target: "renamed"},
		{Op: "setattr", Path: "dir/renamed", Mode: "0604", Mtime: mtime, UID: &uid, GID: &gid},
		{Op: "mkdir", Path: "dir/nested", Mode: "0711"}, {Op: "write", Path: "dir/nested/file", Data: bytes.Clone(raw[123456:127552]), Mode: "0644"},
		{Op: "remove", Path: "dir/alias"}, {Op: "rename", Path: "dir/nested/file", To: "dir/nested/final"},
	}
	records := make([]treeRecord826, len(ops))
	for i, op := range ops {
		records[i] = treeRecord826{uint64(i + 1), baseTime.Add(time.Duration(i+1)*time.Second + time.Duration(i+1)*17*time.Nanosecond).UnixNano(), op}
	}
	commitTime := baseTime.Add(100 * time.Second)
	apply := func(w *FileTree, rec treeRecord826) {
		t.Helper()
		setTime(time.Unix(0, rec.When))
		if e := w.Apply(&rec.Op); e != nil {
			t.Fatal("native operation", rec.Seq, rec.Op.Op, e)
		}
	}
	a, e := OpenStore(aDir)
	if e != nil {
		t.Fatal(e)
	}
	defer a.Close()
	aw, e := a.FileTreeOpen(base.Tree, base.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for _, rec := range records {
		apply(aw, rec)
	}
	setTime(commitTime)
	expected, e := aw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	aw.Close()
	oracle := capture826(t, a, expected)
	b, e := OpenStore(bDir)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if b != nil {
			b.Close()
		}
	}()
	bw, e := b.FileTreeOpen(base.Tree, base.Gen)
	if e != nil {
		t.Fatal(e)
	}
	logPath := filepath.Join(root, "redo-reference")
	file, e := os.OpenFile(logPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	bh := base.Commitment()
	head := append([]byte("TREE826\x00"+base.Tree), bh[:]...)
	if _, e = file.Write(head); e != nil {
		t.Fatal(e)
	}
	if e = file.Sync(); e != nil {
		t.Fatal(e)
	}
	for _, rec := range records {
		if _, e = file.Write(frame826(rec)); e != nil {
			t.Fatal(e)
		}
		if e = file.Sync(); e != nil {
			t.Fatal(e)
		}
		apply(bw, rec)
	}
	if e = file.Close(); e != nil {
		t.Fatal(e)
	}
	if e = syncDir(root); e != nil {
		t.Fatal(e)
	}
	// Controlled loss of unapplied root, not a process/power failure simulation.
	bw.Close()
	if e = b.Close(); e != nil {
		t.Fatal(e)
	}
	b = nil
	b, e = OpenStore(bDir)
	if e != nil {
		t.Fatal(e)
	}
	old, e := b.FileTreeRootAt(base.Tree, 0)
	if e != nil || old.Commitment() != bh || !reflect.DeepEqual(baseReceipt, capture826(t, b, old)) {
		t.Fatal("old head remains exact", e)
	}
	log, e := os.ReadFile(logPath)
	if e != nil {
		t.Fatal(e)
	}
	rows, e := read826(log, head)
	if e != nil || !reflect.DeepEqual(records, rows) {
		t.Fatal("complete owned redo identity", e)
	}
	bw, e = b.FileTreeOpen(base.Tree, base.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for _, rec := range rows {
		apply(bw, rec)
	}
	setTime(commitTime)
	got, e := bw.Commit()
	if e != nil {
		t.Fatal(e)
	}
	bw.Close()
	if got.Commitment() != expected.Commitment() || !reflect.DeepEqual(oracle, capture826(t, b, got)) {
		t.Fatal("exact original native commitment and complete metadata replay", got.Commitment(), expected.Commitment())
	}
	if e = b.Close(); e != nil {
		t.Fatal(e)
	}
	b = nil
	b, e = OpenStore(bDir)
	if e != nil {
		t.Fatal(e)
	}
	final, e := b.FileTreeRootAt(base.Tree, 0)
	if e != nil || final.Commitment() != expected.Commitment() || !reflect.DeepEqual(oracle, capture826(t, b, final)) {
		t.Fatal("exact native reopen", e)
	}
	if p, e := b.Verify(true); e != nil || !p.OK() {
		t.Fatal(e, p.Issues)
	}
	t.Logf("tree826 ops=%d log_bytes=%d exact_root=%x files_and_metadata=%d inode_refs=%v", len(records), len(log), got.Commitment(), len(oracle.info), oracle.info)
	// No production retirement behavior is proposed: subsequent open against
	// base generation must refuse now that the exact successor exists.
	if w, e := b.FileTreeOpen(base.Tree, base.Gen); e == nil {
		w.Close()
		t.Fatal("old generation accepted writer")
	}
}
