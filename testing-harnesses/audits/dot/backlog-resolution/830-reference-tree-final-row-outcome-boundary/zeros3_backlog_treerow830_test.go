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
	"slices"
	"testing"
	"time"
)

type treeRecord830 struct {
	Seq  uint64
	When int64
	Op   FileTreeOp
}

func frame830(r treeRecord830) []byte {
	p, e := json.Marshal(r)
	if e != nil {
		panic(e)
	}
	b := binary.LittleEndian.AppendUint32(nil, uint32(len(p)))
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(p, castagnoliTable))
	return append(b, p...)
}
func read830(raw, head []byte) ([]treeRecord830, error) {
	if len(raw) < len(head) || !bytes.Equal(raw[:len(head)], head) {
		return nil, fmt.Errorf("base identity")
	}
	raw = raw[len(head):]
	var out []treeRecord830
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
		var rec treeRecord830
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
func cloneStore830(t *testing.T, src, dst string) {
	t.Helper()
	if e := os.CopyFS(dst, os.DirFS(src)); e != nil {
		t.Fatal("clone exact closed store", e)
	}
}

type treeReceipt830 struct {
	info   []FileTreeInfo
	hashes map[string][32]byte
}

func capture830(t *testing.T, s *Store, r *FileTreeRoot) treeReceipt830 {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	out := treeReceipt830{hashes: map[string][32]byte{}}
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

type row830 struct {
	Key   []byte
	Value []byte
}
type rowOutcome830 struct {
	Base, Target [32]byte
	Counts       FileTreeCounts
	NextIno      uint64
	Dead         int64
	Woven        bool
	CommitTime   int64
	Rows         []row830
}

func rows830(t *testing.T, s *Store, r *FileTreeRoot) map[string][]byte {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	done := s.beginRead()
	defer done()
	out := map[string][]byte{}
	it := rd.st.view.iter("")
	for it.next() {
		out[it.key] = bytes.Clone(it.val)
	}
	if e = it.err(); e != nil {
		t.Fatal(e)
	}
	return out
}
func TestBacklogTreeRow830(t *testing.T) {
	orig := ftNow
	defer func() { ftNow = orig }()
	baseTime := time.Unix(1700000000, 830).UTC()
	ftNow = func() time.Time { return baseTime }
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_830_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	for _, transient := range []bool{false, true} {
		t.Run(fmt.Sprint(transient), func(t *testing.T) {
			root := t.TempDir()
			baseDir := filepath.Join(root, "base")
			s, e := OpenStore(baseDir)
			if e != nil {
				t.Fatal(e)
			}
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			for _, op := range []FileTreeOp{{Op: "mkdir", Path: "d", Mode: "0750"}, {Op: "write", Path: "d/body", Data: raw[:65536], Mode: "0640"}} {
				if e = w.Apply(&op); e != nil {
					t.Fatal(e)
				}
			}
			base, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			br := rows830(t, s, base)
			s.Close()
			aDir, bDir := filepath.Join(root, "a"), filepath.Join(root, "b")
			cloneStore830(t, baseDir, aDir)
			cloneStore830(t, baseDir, bDir)
			a, e := OpenStore(aDir)
			if e != nil {
				t.Fatal(e)
			}
			defer a.Close()
			aw, e := a.FileTreeOpen(base.Tree, base.Gen)
			if e != nil {
				t.Fatal(e)
			}
			ops := []FileTreeOp{{Op: "link", Path: "d/body", To: "d/alias"}, {Op: "rename", Path: "d/body", To: "d/renamed"}, {Op: "clone", Path: "d/renamed", To: "d/clone"}, {Op: "mkdir", Path: "d/nested"}, {Op: "symlink", Path: "d/link", Target: "renamed"}, {Op: "setattr", Path: "d/renamed", Mode: "0604", Mtime: baseTime.Add(time.Hour).Format(time.RFC3339Nano)}}
			if transient {
				ops = append(ops, FileTreeOp{Op: "write", Path: "d/transient", Data: nil}, FileTreeOp{Op: "remove", Path: "d/transient"}, FileTreeOp{Op: "rename", Path: "d/clone", To: "d/tmp-name"}, FileTreeOp{Op: "rename", Path: "d/tmp-name", To: "d/clone"})
			}
			for i, op := range ops {
				tm := baseTime.Add(time.Duration(i+1)*time.Second + time.Duration(i+3)*time.Nanosecond)
				ftNow = func() time.Time { return tm }
				if e = aw.Apply(&op); e != nil {
					t.Fatal(e)
				}
			}
			// Actual precommit row state is a distinct oracle for invisible tombstones.
			staged := aw.st.view.delta.all()
			stagedKeys := len(staged)
			commitTime := baseTime.Add(100 * time.Second)
			ftNow = func() time.Time { return commitTime }
			target, e := aw.Commit()
			if e != nil {
				t.Fatal(e)
			}
			aw.Close()
			tr := rows830(t, a, target)
			logical := capture830(t, a, target)
			keys := make([]string, 0, len(br)+len(tr))
			seen := map[string]bool{}
			for k := range br {
				seen[k] = true
				keys = append(keys, k)
			}
			for k := range tr {
				if !seen[k] {
					keys = append(keys, k)
				}
			}
			slices.Sort(keys)
			out := rowOutcome830{Base: base.Commitment(), Target: target.Commitment(), Counts: target.Counts, NextIno: target.nextIno, Dead: target.dead, Woven: target.woven, CommitTime: commitTime.UnixNano()}
			for _, k := range keys {
				a, aok := br[k]
				b, bok := tr[k]
				if aok != bok || !bytes.Equal(a, b) {
					out.Rows = append(out.Rows, row830{[]byte(k), bytes.Clone(b)})
				}
			}
			encoded, e := json.Marshal(out)
			if e != nil {
				t.Fatal(e)
			}
			var decoded rowOutcome830
			if e = json.Unmarshal(encoded, &decoded); e != nil || !reflect.DeepEqual(out, decoded) {
				t.Fatal("exact local outcome serialization", e)
			}
			b, e := OpenStore(bDir)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Close()
			bw, e := b.FileTreeOpen(base.Tree, base.Gen)
			if e != nil {
				t.Fatal(e)
			}
			// Reference only, trusted outcomes generated from an actual native target.
			// Restrict to metadata-only operations: base already contains all file data.
			if bw.head.Commitment() != decoded.Base {
				t.Fatal("base mismatch")
			}
			for _, r := range decoded.Rows {
				bw.st.view.delta.set(string(r.Key), r.Value)
			}
			bw.counts, bw.nextIno, bw.dead, bw.woven = decoded.Counts, decoded.NextIno, decoded.Dead, decoded.Woven
			// Per-operation time is deliberately unavailable during outcome replay; rows
			// are actual post-operation native bytes. Only root publication time is fixed.
			ftNow = func() time.Time { return time.Unix(0, decoded.CommitTime).UTC() }
			got, e := bw.Commit()
			if e != nil {
				t.Fatal(e)
			}
			bw.Close()
			if !reflect.DeepEqual(tr, rows830(t, b, got)) || !reflect.DeepEqual(logical, capture830(t, b, got)) {
				t.Fatal("complete native logical outcome differs")
			}
			if p, e := b.Verify(true); e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
			t.Logf("tree830 transient=%t ops=%d base_rows=%d target_rows=%d precommit_delta=%d outcome_delta=%d log_bytes=%d exact_root=%t target=%x actual=%x", transient, len(ops), len(br), len(tr), stagedKeys, len(out.Rows), len(encoded), target.Commitment() == got.Commitment(), target.Commitment(), got.Commitment())
			// A representation commitment is never silently equated with logical equality.
		})
	}
}
