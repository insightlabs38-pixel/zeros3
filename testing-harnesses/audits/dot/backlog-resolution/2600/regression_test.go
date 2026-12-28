package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type arrowFile2600 struct {
	SHA   string
	Bytes int64
}
type arrowRow2600 struct {
	Name, Path, MergedSHA string
	Sparse                bool
	Rows, MergedBytes     int64
	DictionaryMessages    int64
	Files                 map[string]arrowFile2600
	Selected              []struct {
		Chunk, Block, Rows, Bytes int
		SHA                       string
	}
}
type arrowSink2600 struct {
	h           hash.Hash
	n           int64
	max, writes int
	cancel      context.CancelFunc
}

func (w *arrowSink2600) Write(b []byte) (int, error) {
	n, e := w.h.Write(b)
	w.n += int64(n)
	w.max = max(w.max, n)
	w.writes++
	if w.cancel != nil {
		w.cancel()
	}
	return n, e
}

type arrowShort2600 struct{}

func (arrowShort2600) Write(b []byte) (int, error) { return len(b) - 1, nil }
func loadArrowSource2600(t *testing.T, s *Store, r arrowRow2600) *FileTreeRoot {
	t.Helper()
	root, e := s.FileTreeCreate()
	if e != nil {
		t.Fatal(e)
	}
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	for k, x := range r.Files {
		var src, dst string
		if r.Sparse {
			src = filepath.Join(r.Path, k)
			dst = "/frame/" + k
		} else {
			src = r.Path
			dst = "/frame"
		}
		b, e := os.ReadFile(src)
		if e != nil || int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
			t.Fatal("actual Arrow source pin", src, e)
		}
		if e = w.MkdirAll(filepath.Dir(dst), 0700); e != nil {
			t.Fatal(e)
		}
		f, e := w.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
		if e != nil {
			t.Fatal(e)
		}
		n, e := f.WriteAt(b, 0)
		if e != nil || n != len(b) {
			t.Fatal("source write", n, e)
		}
		if e = f.Close(); e != nil {
			t.Fatal(e)
		}
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Close(); e != nil {
		t.Fatal(e)
	}
	s.sealSegments()
	return root
}
func TestBacklogNativeBatchArrow2600(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if raw := os.Getenv("ZS_BATCH_ARROW_CLI_2600"); raw != "" {
		var args []string
		must(json.Unmarshal([]byte(raw), &args))
		runArray(args)
		return
	}
	var rows []arrowRow2600
	b, e := os.ReadFile("/tmp/zs-resume/studies/2596/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &rows))
	var dict arrowRow2600
	b, e = os.ReadFile("/tmp/zs-resume/studies/2597/fixture.json")
	must(e)
	must(json.Unmarshal(b, &dict))
	for i := range rows {
		if rows[i].Name == dict.Name {
			rows[i] = dict
		}
	}
	type part struct {
		Name, SHA   string
		First, End  int
		Rows, Bytes int64
	}
	var partial []part
	b, e = os.ReadFile("/tmp/zs-resume/studies/2601/fixtures.json")
	must(e)
	must(json.Unmarshal(b, &partial))
	base := "/workspace/scratch/59970b1bf780/zs-batch-arrow-native2600"
	must(os.MkdirAll(base, 0700))
	lane, e := os.MkdirTemp(base, "lane-")
	must(e)
	type receipt struct {
		Path, SHA   string
		Rows, Bytes int64
	}
	var receipts []receipt
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			home := t.TempDir()
			s, e := OpenStore(home)
			must(e)
			defer s.Close()
			root := loadArrowSource2600(t, s, r)
			info, e := s.BatchFrameInspect(root.Tree, root.Gen, "/frame")
			must(e)
			if info.Serializer != "arrow" {
				t.Fatal("serializer")
			}
			dest := filepath.Join(lane, r.Name+".arrow")
			st, e := s.batchArrowFile(context.Background(), root.Tree, root.Gen, "/frame", 0, -1, dest)
			must(e)
			b, e := os.ReadFile(dest)
			must(e)
			if int64(len(b)) != r.MergedBytes || fmt.Sprintf("%x", sha256.Sum256(b)) != r.MergedSHA || st.Blocks != int64(len(r.Selected)) || st.DeclaredRows != r.Rows || st.DictionaryMessages != r.DictionaryMessages || st.Bytes != r.MergedBytes {
				t.Fatal("actual complete Arrow stream", st)
			}
			receipts = append(receipts, receipt{dest, r.MergedSHA, r.Rows, r.MergedBytes})
			for _, q := range partial {
				if q.Name != r.Name {
					continue
				}
				sink := &arrowSink2600{h: sha256.New()}
				st, e := s.BatchArrowReadTo(context.Background(), root.Tree, root.Gen, "/frame", q.First, q.End, sink)
				must(e)
				if sink.n != q.Bytes || fmt.Sprintf("%x", sink.h.Sum(nil)) != q.SHA || st.DeclaredRows != q.Rows || st.Bytes != q.Bytes || sink.max > 4<<20 {
					t.Fatal("actual selective Arrow interval", q, st)
				}
			}
			if r.Name == "go-dictionary" {
				head, e := s.BatchFrameChunk(root.Tree, root.Gen, "/frame", 0)
				must(e)
				last, e := s.BatchFrameChunk(root.Tree, root.Gen, "/frame", 3)
				must(e)
				if info.Chunks != 4 || head.DeclaredDecodedBytes != 55408 || last.DeclaredDecodedBytes != 48384 {
					t.Fatal("actual fixed VL producer geometry", head, last)
				}
				q := r.Selected[len(r.Selected)-1]
				raw, _, e := s.BatchBlockRead(context.Background(), root.Tree, root.Gen, "/frame", q.Chunk, q.Block)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(raw)) != q.SHA {
					t.Fatal("fixed raw block")
				}
				must(s.Close())
				args := []string{"batch-arrow", "-store", home, "-gen", fmt.Sprint(root.Gen), "-out", dest, root.Tree, "/frame", "1", "3"}
				call := func(args []string) ([]byte, error) {
					b, e := json.Marshal(args)
					must(e)
					c := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeBatchArrow2600$")
					c.Env = append(os.Environ(), "ZS_BATCH_ARROW_CLI_2600="+string(b))
					return c.CombinedOutput()
				}
				// Keep full exported output for independent verification; exercise CLI on a separate prior file.
				cli := filepath.Join(lane, "dictionary-cli.arrow")
				must(os.WriteFile(cli, []byte("prior"), 0600))
				args[6] = cli
				reply, e := call(args)
				if e != nil {
					t.Fatal("actual Arrow CLI", e, string(reply))
				}
				var report BatchArrowStats
				must(json.NewDecoder(bytes.NewReader(reply)).Decode(&report))
				var qpart part
				for _, q := range partial {
					if q.Name == r.Name && q.First == 1 {
						qpart = q
					}
				}
				actual, e := os.ReadFile(cli)
				must(e)
				fi, e := os.Stat(cli)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(actual)) != qpart.SHA || report.DeclaredRows != qpart.Rows || fi.Mode().Perm() != 0600 {
					t.Fatal("actual CLI partial bytes/mode", report)
				}
				receipts = append(receipts, receipt{cli, qpart.SHA, qpart.Rows, qpart.Bytes})
				args[len(args)-1] = "99999"
				if _, e = call(args); e == nil {
					t.Fatal("invalid CLI selection")
				}
				after, e := os.ReadFile(cli)
				must(e)
				if !bytes.Equal(after, actual) {
					t.Fatal("atomic prior Arrow output lost")
				}
				s, e = OpenStore(home)
				must(e)
				defer s.Close()
			}
			ctx, cancel := context.WithCancel(context.Background())
			sink := &arrowSink2600{h: sha256.New(), cancel: cancel}
			if _, e = s.BatchArrowReadTo(ctx, root.Tree, root.Gen, "/frame", 0, -1, sink); e == nil || sink.writes != 1 {
				t.Fatal("cancellation", e, sink.writes)
			}
			if _, e = s.BatchArrowReadTo(context.Background(), root.Tree, root.Gen, "/frame", 0, -1, arrowShort2600{}); e != io.ErrShortWrite {
				t.Fatal("short writer", e)
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual native %s Arrow blocks=%d rows=%d raw stream bytes=%d dictionary messages=%d", r.Name, st.Blocks, st.DeclaredRows, st.Bytes, st.DictionaryMessages)
		})
	}
	b, e = json.MarshalIndent(receipts, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(lane, "external.json"), b, 0600))
	t.Logf("actual native Arrow export %s", lane)
}
func TestBacklogBatchArrowSerializer2600(t *testing.T) {
	var rows []arrowRow2600
	b, e := os.ReadFile("/tmp/zs-resume/studies/2590/fixtures.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	var row arrowRow2600
	for _, r := range rows {
		if r.Name == "zlib-contiguous" {
			row = r
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	root := loadArrowSource2600(t, s, row)
	dest := filepath.Join(t.TempDir(), "prior.arrow")
	if e = os.WriteFile(dest, []byte("prior"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = s.batchArrowFile(context.Background(), root.Tree, root.Gen, "/frame", 0, -1, dest); e == nil {
		t.Fatal("MessagePack wrongly declared Arrow")
	}
	b, e = os.ReadFile(dest)
	if e != nil || string(b) != "prior" {
		t.Fatal("previous output", e)
	}
}
