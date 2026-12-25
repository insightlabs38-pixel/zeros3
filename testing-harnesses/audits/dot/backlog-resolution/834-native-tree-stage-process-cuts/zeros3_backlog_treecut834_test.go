package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"
)

func cloneStore834(t *testing.T, src, dst string) {
	t.Helper()
	if e := os.CopyFS(dst, os.DirFS(src)); e != nil {
		t.Fatal("clone exact closed store", e)
	}
}

type treeReceipt834 struct {
	info   []FileTreeInfo
	hashes map[string][32]byte
}

func capture834(t *testing.T, s *Store, r *FileTreeRoot) treeReceipt834 {
	t.Helper()
	rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer rd.Close()
	out := treeReceipt834{hashes: map[string][32]byte{}}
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

type row834 struct {
	Key   []byte
	Value []byte
}

func rows834(t *testing.T, s *Store, r *FileTreeRoot) map[string][]byte {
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

type payload834 struct {
	SHA  [32]byte
	Data []byte
}
type preOutcome834 struct {
	Base       [32]byte
	Counts     FileTreeCounts
	NextIno    uint64
	Dead       int64
	Woven      bool
	CommitTime int64
	Rows       []row834
	Payloads   []payload834
}

type intent834 struct {
	Tree    string
	Gen     uint64
	Target  [32]byte
	Outcome preOutcome834
}

func durable834(path string, b []byte) error {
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
func apply834(t *testing.T, s *Store, in intent834, cut bool) *FileTreeRoot {
	t.Helper()
	bw, e := s.FileTreeOpen(in.Tree, in.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer bw.Close()
	o := in.Outcome
	if bw.head.Commitment() != o.Base {
		t.Fatal("wrong base")
	}
	pin := s.beginOp()
	defer pin()
	for _, p := range o.Payloads {
		if sha256.Sum256(p.Data) != p.SHA {
			t.Fatal("payload identity")
		}
		if _, e = s.casWriteSum(p.SHA, p.Data); e != nil {
			t.Fatal(e)
		}
	}
	for _, r := range o.Rows {
		bw.st.view.delta.set(string(r.Key), r.Value)
	}
	bw.counts, bw.nextIno, bw.dead, bw.woven = o.Counts, o.NextIno, o.Dead, o.Woven
	ftNow = func() time.Time { return time.Unix(0, o.CommitTime).UTC() }
	if cut {
		testHook = func(point string) {
			if point == hookVolumeBlocksStored {
				fmt.Println("controlled cut staged-before-root")
				os.Exit(0)
			}
		}
	}
	got, e := bw.Commit()
	if e != nil || got.Commitment() != in.Target || got.Gen != in.Gen+1 {
		t.Fatal("exact target", e)
	}
	if cut {
		t.Fatal("commit staging hook not invoked")
	}
	return got
}
func TestBacklogTreeOutcome834Child(t *testing.T) {
	mode := os.Getenv("ZEROS3_834_CUT")
	if mode == "" {
		t.Skip("subprocess only")
	}
	d := os.Getenv("ZEROS3_834_DIR")
	raw, e := os.ReadFile(filepath.Join(d, "intent.json"))
	if e != nil {
		t.Fatal(e)
	}
	var in intent834
	if e = json.Unmarshal(raw, &in); e != nil {
		t.Fatal(e)
	}
	s, e := OpenStore(filepath.Join(d, "store"))
	if e != nil {
		t.Fatal(e)
	}
	if mode == "intent-before-payload" {
		fmt.Println("controlled cut " + mode)
		os.Exit(0)
	}
	if mode != "staged-before-root" && mode != "after-root" {
		t.Fatal("unknown mode")
	}
	apply834(t, s, in, mode == "staged-before-root")
	fmt.Println("controlled cut " + mode)
	os.Exit(0)
}
func TestBacklogTreeOutcome834(t *testing.T) {
	orig := ftNow
	defer func() { ftNow = orig }()
	baseTime := time.Unix(1700000000, 834).UTC()
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_834_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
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
			cloneStore834(t, baseDir, aDir)
			cloneStore834(t, baseDir, bDir)
			a, e := OpenStore(aDir)
			if e != nil {
				t.Fatal(e)
			}
			defer a.Close()
			b, e := OpenStore(bDir)
			if e != nil {
				t.Fatal(e)
			}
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
			outcome := preOutcome834{Base: base.Commitment(), Counts: aw.counts, NextIno: aw.nextIno, Dead: aw.dead, Woven: aw.woven, CommitTime: commitTime.UnixNano()}
			needed := map[[32]byte]int64{}
			metaBytes := 0
			for _, r := range aw.st.view.delta.all() {
				outcome.Rows = append(outcome.Rows, row834{[]byte(r.key), bytes.Clone(r.val)})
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
				outcome.Payloads = append(outcome.Payloads, payload834{sum, bytes.Clone(d)})
				payloadBytes += len(d)
			}
			encoded, e := json.Marshal(outcome)
			if e != nil {
				t.Fatal(e)
			}
			var decoded preOutcome834
			if e = json.Unmarshal(encoded, &decoded); e != nil || !reflect.DeepEqual(outcome, decoded) {
				t.Fatal("exact owned outcome serialization", e)
			}
			ftNow = func() time.Time { return commitTime }
			target, e := aw.Commit()
			if e != nil {
				t.Fatal(e)
			}
			aw.Close()
			oracle := capture834(t, a, target)
			tr := rows834(t, a, target)

			in := intent834{base.Tree, base.Gen, target.Commitment(), decoded}
			record, e := json.Marshal(in)
			if e != nil {
				t.Fatal(e)
			}
			exe, e := os.Executable()
			if e != nil {
				t.Fatal(e)
			}
			baseReceipt := capture834(t, b, base)
			if e = b.Close(); e != nil {
				t.Fatal(e)
			}
			for _, mode := range []string{"intent-before-payload", "staged-before-root", "after-root"} {
				cutDir := filepath.Join(dir, mode)
				if e = os.Mkdir(cutDir, 0700); e != nil {
					t.Fatal(e)
				}
				cloneStore834(t, baseDir, filepath.Join(cutDir, "store"))
				if e = durable834(filepath.Join(cutDir, "intent.json"), record); e != nil {
					t.Fatal(e)
				}
				cmd := exec.Command(exe, "-test.run", "^TestBacklogTreeOutcome834Child$", "-test.v")
				cmd.Env = append(os.Environ(), "ZEROS3_834_DIR="+cutDir, "ZEROS3_834_CUT="+mode)
				receipt, e := cmd.CombinedOutput()
				if e != nil || !bytes.Contains(receipt, []byte("controlled cut "+mode)) {
					t.Fatal("subprocess cut", mode, e, string(receipt))
				}
				q, e := OpenStore(filepath.Join(cutDir, "store"))
				if e != nil {
					t.Fatal(e)
				}
				got, e := q.FileTreeRootAt(base.Tree, 0)
				if e != nil {
					t.Fatal(e)
				}
				proof, e := os.ReadFile(filepath.Join(cutDir, "intent.json"))
				if e != nil || !bytes.Equal(proof, record) {
					t.Fatal("durable intent bytes", e)
				}
				replay := mode != "after-root"
				if replay {
					if got.Gen != base.Gen || got.Commitment() != base.Commitment() || !reflect.DeepEqual(baseReceipt, capture834(t, q, got)) {
						t.Fatal("old native root not exact")
					}
					var recovered intent834
					if e = json.Unmarshal(proof, &recovered); e != nil {
						t.Fatal(e)
					}
					got = apply834(t, q, recovered, false)
				}
				if got.Gen != target.Gen || got.Commitment() != target.Commitment() || !reflect.DeepEqual(tr, rows834(t, q, got)) || !reflect.DeepEqual(oracle, capture834(t, q, got)) {
					t.Fatal("exact recovered identity", mode)
				}
				if p, e := q.Verify(true); e != nil || !p.OK() {
					t.Fatal(e, p.Issues)
				}
				if e = q.Close(); e != nil {
					t.Fatal(e)
				}
				t.Logf("tree834 transient=%t cut=%s replay=%t ops=%d rows=%d row_bytes=%d payload_bytes=%d inline_bytes=%d intent_bytes=%d target=%x", transient, mode, replay, len(ops), len(outcome.Rows), metaBytes, payloadBytes, inlineBytes, len(record), target.Commitment())
			}
		})
	}
}
