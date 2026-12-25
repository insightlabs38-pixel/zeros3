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

type treeRecord832 struct {
	Seq  uint64
	When int64
	Op   FileTreeOp
}

func frame832(r treeRecord832) []byte {
	p, e := json.Marshal(r)
	if e != nil {
		panic(e)
	}
	b := binary.LittleEndian.AppendUint32(nil, uint32(len(p)))
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(p, castagnoliTable))
	return append(b, p...)
}
func read832(raw, head []byte) ([]treeRecord832, error) {
	if len(raw) < len(head) || !bytes.Equal(raw[:len(head)], head) {
		return nil, fmt.Errorf("base identity")
	}
	raw = raw[len(head):]
	var out []treeRecord832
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
		var rec treeRecord832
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
func cloneStore832(t *testing.T, src, dst string) {
	t.Helper()
	if e := os.CopyFS(dst, os.DirFS(src)); e != nil {
		t.Fatal("clone exact closed store", e)
	}
}

type treeReceipt832 struct {
	info   []FileTreeInfo
	hashes map[string][32]byte
}

func capture832(t *testing.T, s *Store, r *FileTreeRoot) treeReceipt832 {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	out := treeReceipt832{hashes: map[string][32]byte{}}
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

type row832 struct {
	Key   []byte
	Value []byte
}
type rowOutcome832 struct {
	Base, Target [32]byte
	Counts       FileTreeCounts
	NextIno      uint64
	Dead         int64
	Woven        bool
	CommitTime   int64
	Rows         []row832
}

func rows832(t *testing.T, s *Store, r *FileTreeRoot) map[string][]byte {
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

type payload832 struct {
	SHA  [32]byte
	Data []byte
}
type preOutcome832 struct {
	Base       [32]byte
	Counts     FileTreeCounts
	NextIno    uint64
	Dead       int64
	Woven      bool
	CommitTime int64
	Rows       []row832
	Payloads   []payload832
}

func TestBacklogTreeOutcome832(t *testing.T) {
	orig := ftNow
	defer func() { ftNow = orig }()
	baseTime := time.Unix(1700000000, 832).UTC()
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_832_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	for _, transient := range []bool{false, true} {
		t.Run(fmt.Sprint(transient), func(t *testing.T) {
			ftNow = func() time.Time { return baseTime }
			dir := t.TempDir()
			baseDir := filepath.Join(dir, "base")
			s, e := OpenStore(baseDir)
			if e != nil {
				t.Fatal(e)
			}
			w, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			if e = w.Apply(&FileTreeOp{Op: "write", Path: "body", Data: raw[:262144], Mode: "0600"}); e != nil {
				t.Fatal(e)
			}
			base, e := w.Commit()
			if e != nil {
				t.Fatal(e)
			}
			w.Close()
			s.Close()
			aDir, bDir := filepath.Join(dir, "a"), filepath.Join(dir, "b")
			cloneStore832(t, baseDir, aDir)
			cloneStore832(t, baseDir, bDir)
			a, e := OpenStore(aDir)
			if e != nil {
				t.Fatal(e)
			}
			defer a.Close()
			b, e := OpenStore(bDir)
			if e != nil {
				t.Fatal(e)
			}
			defer b.Close()
			aw, e := a.FileTreeOpen(base.Tree, base.Gen)
			if e != nil {
				t.Fatal(e)
			}
			ops := []FileTreeOp{{Op: "write", Path: "body", Offset: 1024, Data: raw[300000:365536]}, {Op: "append", Path: "body", Data: raw[500000:532768]}, {Op: "link", Path: "body", To: "alias"}, {Op: "rename", Path: "body", To: "renamed"}, {Op: "clone", Path: "renamed", To: "clone"}, {Op: "punch", Path: "clone", Offset: 16384, Length: 8192}, {Op: "setattr", Path: "renamed", Mode: "0644"}, {Op: "symlink", Path: "sym", Target: "renamed"}}
			if transient {
				ops = append(ops, FileTreeOp{Op: "write", Path: "tmp", Data: raw[700000:704096]}, FileTreeOp{Op: "remove", Path: "tmp"}, FileTreeOp{Op: "rename", Path: "clone", To: "tmp-clone"}, FileTreeOp{Op: "rename", Path: "tmp-clone", To: "clone"})
			}
			var inlineBytes int
			for i, op := range ops {
				tm := baseTime.Add(time.Duration(i+1)*time.Second + time.Duration(i+1)*11*time.Nanosecond)
				ftNow = func() time.Time { return tm }
				if e = aw.Apply(&op); e != nil {
					t.Fatal(e)
				}
				inlineBytes += len(op.Data)
			}
			// Existing explicit native flush stages verified chunks and immutable rows.
			// This reference is constrained to no intermediate metadata fold.
			if e = aw.flush(true); e != nil {
				t.Fatal(e)
			}
			if aw.st.view.tree != base.tree || !reflect.DeepEqual(aw.refs, base.runs) {
				t.Fatal("unexpected intermediate fold; capture contract narrower")
			}
			commitTime := baseTime.Add(100 * time.Second)
			outcome := preOutcome832{Base: base.Commitment(), Counts: aw.counts, NextIno: aw.nextIno, Dead: aw.dead, Woven: aw.woven, CommitTime: commitTime.UnixNano()}
			needed := map[[32]byte]int64{}
			metaBytes := 0
			for _, r := range aw.st.view.delta.all() {
				outcome.Rows = append(outcome.Rows, row832{[]byte(r.key), bytes.Clone(r.val)})
				metaBytes += len(r.key) + len(r.val)
				if len(r.val) > 0 && len(r.key) > 8 && r.key[8] == ftKindExtent && r.val[0] != ftInline {
					ex, e := ftDecodeExtent(r.key, r.val)
					if e != nil {
						t.Fatal(e)
					}
					ex.chunks(func(sum [32]byte, n int64) {
						if prev, ok := needed[sum]; ok && prev != n {
							t.Fatal("chunk geometry")
						}
						needed[sum] = n
					})
				}
			}
			order := make([][32]byte, 0, len(needed))
			for sum := range needed {
				order = append(order, sum)
			}
			slices.SortFunc(order, func(x, y [32]byte) int { return bytes.Compare(x[:], y[:]) })
			var payloadBytes int
			for _, sum := range order {
				n := needed[sum]
				if _, e := b.casStat(sum); e == nil {
					d, e := b.casRead(sum)
					if e != nil || int64(len(d)) != n || sha256.Sum256(d) != sum {
						t.Fatal("existing native chunk proof", e)
					}
					continue
				} else if !os.IsNotExist(e) {
					t.Fatal(e)
				}
				d, e := a.casRead(sum)
				if e != nil || int64(len(d)) != n || sha256.Sum256(d) != sum {
					t.Fatal("actual source chunk proof", e)
				}
				outcome.Payloads = append(outcome.Payloads, payload832{sum, bytes.Clone(d)})
				payloadBytes += len(d)
			}
			encoded, e := json.Marshal(outcome)
			if e != nil {
				t.Fatal(e)
			}
			var decoded preOutcome832
			if e = json.Unmarshal(encoded, &decoded); e != nil || !reflect.DeepEqual(outcome, decoded) {
				t.Fatal("exact owned outcome serialization", e)
			}
			ftNow = func() time.Time { return commitTime }
			target, e := aw.Commit()
			if e != nil {
				t.Fatal(e)
			}
			aw.Close()
			oracle := capture832(t, a, target)
			tr := rows832(t, a, target)
			// Reference row application from a trusted exact native capture only.
			bw, e := b.FileTreeOpen(base.Tree, base.Gen)
			if e != nil {
				t.Fatal(e)
			}
			if bw.head.Commitment() != decoded.Base {
				t.Fatal("wrong base")
			}
			pin := b.beginOp()
			defer pin()
			for _, p := range decoded.Payloads {
				if sha256.Sum256(p.Data) != p.SHA {
					t.Fatal("exact payload identity")
				}
				if _, e = b.casWriteSum(p.SHA, p.Data); e != nil {
					t.Fatal(e)
				}
			}
			for _, r := range decoded.Rows {
				bw.st.view.delta.set(string(r.Key), r.Value)
			}
			bw.counts, bw.nextIno, bw.dead, bw.woven = decoded.Counts, decoded.NextIno, decoded.Dead, decoded.Woven
			ftNow = func() time.Time { return time.Unix(0, decoded.CommitTime).UTC() }
			got, e := bw.Commit()
			if e != nil {
				t.Fatal(e)
			}
			bw.Close()
			if !reflect.DeepEqual(tr, rows832(t, b, got)) || !reflect.DeepEqual(oracle, capture832(t, b, got)) {
				t.Fatal("complete native replay mismatch")
			}
			if p, e := b.Verify(true); e != nil || !p.OK() {
				t.Fatal(e, p.Issues)
			}
			t.Logf("tree832 transient=%t ops=%d rows=%d row_bytes=%d chunks=%d new_payloads=%d payload_bytes=%d offered_inline=%d serialized_bytes=%d exact_root=%t target=%x actual=%x", transient, len(ops), len(outcome.Rows), metaBytes, len(needed), len(outcome.Payloads), payloadBytes, inlineBytes, len(encoded), target.Commitment() == got.Commitment(), target.Commitment(), got.Commitment())
		})
	}
}
