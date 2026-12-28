package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type bridgeFile2577 struct {
	SHA   string
	Bytes int64
}
type bridgeQuery2577 struct{ Region, SHA string }
type bridgeRow2577 struct {
	Name, Source, Path, Dtype string
	Stage, Format             int
	Trimmed                   bool
	SourceFiles, Files        map[string]bridgeFile2577
	Queries                   []bridgeQuery2577
}

func TestBacklogNativeN5Convert2577(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if raw := os.Getenv("ZS_N5_CONVERT_CLI_2577"); raw != "" {
		var args []string
		must(json.Unmarshal([]byte(raw), &args))
		runArray(args)
		return
	}
	var rows []bridgeRow2577
	// Source manifests with a target-files array: decode only source fields.
	for _, id := range []string{"2571", "2572", "2575"} {
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + id + "/fixtures.json")
		must(e)
		var r []struct {
			Name, Source  string
			Stage, Format int
			Trimmed       bool
			SourceFiles   map[string]bridgeFile2577
			Queries       []bridgeQuery2577
		}
		must(json.Unmarshal(b, &r))
		for _, x := range r {
			if id != "2575" && (x.Format != 3 || x.Trimmed) {
				continue
			}
			rows = append(rows, bridgeRow2577{Name: x.Name, Source: x.Source, Stage: x.Stage, SourceFiles: x.SourceFiles, Queries: x.Queries})
		}
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2562/datasets.json")
	must(e)
	var java []bridgeRow2577
	must(json.Unmarshal(b, &java))
	for _, r := range java {
		r.Source, r.SourceFiles = r.Path, r.Files
		rows = append(rows, r)
	}
	baseOut := "/workspace/scratch/59970b1bf780/zs-n5-zarr-native2577"
	must(os.MkdirAll(baseOut, 0700))
	lane, e := os.MkdirTemp(baseOut, "lane-")
	must(e)
	type receipt struct {
		Path, Dtype string
		Queries     []bridgeQuery2577
	}
	var receipts []receipt
	for _, row := range rows {
		t.Run(fmt.Sprintf("%s-%d", row.Name, row.Stage), func(t *testing.T) {
			home := t.TempDir()
			s, e := OpenStore(home)
			must(e)
			defer s.Close()
			source, e := s.FileTreeCreate()
			must(e)
			w, e := s.FileTreeOpen(source.Tree, source.Gen)
			must(e)
			for path, x := range row.SourceFiles {
				b, e := os.ReadFile(filepath.Join(row.Source, path))
				must(e)
				if int64(len(b)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != x.SHA {
					t.Fatal("pin", path)
				}
				if path == "attributes.json" && row.Name == "large-raw" {
					var m map[string]json.RawMessage
					must(json.Unmarshal(b, &m))
					m["units"] = json.RawMessage(`"K"`)
					m["source_attributes"] = json.RawMessage(`{"nested":[1,true,"example"]}`)
					b, e = json.Marshal(m)
					must(e)
				}
				name := "/n5/" + path
				must(w.MkdirAll(filepath.Dir(name), 0700))
				f, e := w.OpenFile(name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
				must(e)
				n, e := f.WriteAt(b, 0)
				must(e)
				if n != len(b) {
					t.Fatal("source write")
				}
				must(f.Close())
			}
			source, e = w.Commit()
			must(e)
			must(w.Close())
			s.sealSegments()
			st, e := s.N5ToZarr(context.Background(), source.Tree, source.Gen, "/n5", "new", 0, "/dataset")
			must(e)
			if st.Source.Commitment != fmt.Sprintf("%x", source.Commitment()) || st.Source.Generation != source.Gen || st.Generation == 0 || st.DirectBlocks+st.ReencodedBlocks != int64(len(row.SourceFiles)-1) {
				t.Fatal("source/target identity", st)
			}
			if row.Name == "large-raw" && (st.NamedBytes != 339200 || st.CopiedBytes != 0 || st.ReencodedBlocks != 0) {
				t.Fatal("actual large source reuse", st)
			}
			if strings.HasSuffix(row.Name, "trimmed") && (st.DirectBlocks != 59 || st.ReencodedBlocks != 1) {
				t.Fatal("mixed trimmed reference", st)
			}
			for _, q := range row.Queries {
				b, _, e := s.ArrayRead(st.Tree, st.Generation, "/dataset", q.Region, false)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal("target semantic", q, st)
				}
			}
			r, e := s.FileTreeRootAt(source.Tree, 0)
			must(e)
			if r.Gen != source.Gen || r.Commitment() != source.Commitment() {
				t.Fatal("source changed")
			}
			if _, e = s.N5ToZarr(context.Background(), source.Tree, source.Gen, "/n5", st.Tree, st.Generation, "/dataset"); !errors.Is(e, fs.ErrExist) {
				t.Fatal("nonempty target accepted", e)
			}
			target, e := s.FileTreeRootAt(st.Tree, 0)
			must(e)
			if target.Gen != st.Generation {
				t.Fatal("failed target changed")
			}
			rd, e := s.FileTreeOpenReader(st.Tree, st.Generation)
			must(e)
			out := filepath.Join(lane, fmt.Sprintf("%s-%d", row.Name, row.Stage))
			must(os.MkdirAll(out, 0700))
			must(rd.Walk("/dataset", func(f FileTreeInfo) error {
				if f.Type != 0 {
					return nil
				}
				ff, e := rd.Open("/dataset/" + f.Path)
				if e != nil {
					return e
				}
				b := make([]byte, f.Size)
				n, e := ff.ReadAt(b, 0)
				if e != nil || n != len(b) {
					return fmt.Errorf("export %d %v", n, e)
				}
				if row.Name == "large-raw" && f.Path == "zarr.json" {
					var m struct{ Attributes map[string]json.RawMessage }
					if e = json.Unmarshal(b, &m); e != nil {
						return e
					}
					if !bytes.Equal(m.Attributes["units"], []byte(`"K"`)) || !bytes.Equal(m.Attributes["source_attributes"], []byte(`{"nested":[1,true,"example"]}`)) {
						return fmt.Errorf("custom attributes lost")
					}
				}
				dest := filepath.Join(out, f.Path)
				if e = os.MkdirAll(filepath.Dir(dest), 0700); e != nil {
					return e
				}
				return os.WriteFile(dest, b, 0600)
			}))
			must(rd.Check())
			must(rd.Close())
			receipts = append(receipts, receipt{out, st.Source.DataType, row.Queries})
			if row.Name == "large-raw" {
				more, e := s.N5ToZarr(context.Background(), source.Tree, source.Gen, "/n5", st.Tree, st.Generation, "/second")
				must(e)
				if more.Generation <= st.Generation {
					t.Fatal("existing empty target")
				}
				if _, e = s.N5ToZarr(context.Background(), source.Tree, source.Gen, "/n5", st.Tree, st.Generation, "/third"); e == nil {
					t.Fatal("stale destination admitted")
				}
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				if _, e = s.N5ToZarr(ctx, source.Tree, source.Gen, "/n5", "new", 0, "/dataset"); e == nil {
					t.Fatal("cancel")
				}
				must(s.Close())
				args := []string{"n5-to-zarr", "-store", home, "-gen", fmt.Sprint(source.Gen), source.Tree, "/n5", "new", "/via-cli"}
				raw, e := json.Marshal(args)
				must(e)
				cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeN5Convert2577$")
				cmd.Env = append(os.Environ(), "ZS_N5_CONVERT_CLI_2577="+string(raw))
				reply, e := cmd.CombinedOutput()
				if e != nil {
					t.Fatal("actual CLI", e, string(reply))
				}
				var cli N5ZarrConversion
				must(json.NewDecoder(bytes.NewReader(reply)).Decode(&cli))
				s, e = OpenStoreShared(home)
				must(e)
				defer s.Close()
				q := row.Queries[1]
				b, _, e := s.ArrayRead(cli.Tree, cli.Generation, "/via-cli", q.Region, false)
				must(e)
				if fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
					t.Fatal("CLI target semantic")
				}
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			t.Logf("actual %s stage=%d target=%s direct=%d reencoded=%d named=%d copied=%d new encoded=%d selected=%d", row.Name, row.Stage, st.Codec, st.DirectBlocks, st.ReencodedBlocks, st.NamedBytes, st.CopiedBytes, st.ReencodedBytes, len(row.Queries))
		})
	}
	b, e = json.MarshalIndent(receipts, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(lane, "external.json"), b, 0600))
	t.Logf("actual native conversion export %s count=%d", lane, len(receipts))
}
