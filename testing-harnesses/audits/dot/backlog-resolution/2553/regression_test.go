package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

type b2FeatureFile2553 struct {
	SHA   string
	Bytes int64
}
type b2FeatureQuery2553 struct {
	Region, CanonicalSHA, Dtype string
	Shape                       []int64
}

func TestBacklogNativeB2ND2553(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	if raw := os.Getenv("ZS_B2ND_CLI_2553"); raw != "" {
		var a []string
		must(json.Unmarshal([]byte(raw), &a))
		runArray(a)
		return
	}
	type frame struct {
		Name, Mode, Path, Dtype string
		Stage                   int
		Shape                   []int64
		Files                   map[string]b2FeatureFile2553
		Queries                 []b2FeatureQuery2553
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/2553/fixtures.json")
	must(e)
	var frames []frame
	must(json.Unmarshal(b, &frames))
	grouping := map[string][]frame{}
	for _, f := range frames {
		k := f.Name + "-" + f.Mode
		grouping[k] = append(grouping[k], f)
	}
	baseOut := "/workspace/scratch/59970b1bf780/zs-b2nd-native2553"
	must(os.MkdirAll(baseOut, 0700))
	run, e := os.MkdirTemp(baseOut, "native-")
	must(e)
	type external struct {
		Path, Dtype, SHA string
		Shape            []int64
	}
	var npy []external
	for _, key := range slices.Sorted(maps.Keys(grouping)) {
		t.Run(key, func(t *testing.T) {
			home := t.TempDir()
			s, e := OpenStore(home)
			must(e)
			defer func() { s.Close() }()
			root, e := s.FileTreeCreate()
			must(e)
			prior := map[string]b2FeatureFile2553{}
			var previous *FileTreeRoot
			var prevQueries []b2FeatureQuery2553
			for _, f := range grouping[key] {
				w, e := s.FileTreeOpen(root.Tree, root.Gen)
				must(e)
				for n := range prior {
					if _, ok := f.Files[n]; !ok {
						must(w.Remove("/" + n))
					}
				}
				for _, name := range slices.Sorted(maps.Keys(f.Files)) {
					x := f.Files[name]
					path := f.Path
					if f.Mode == "sparse" {
						path = filepath.Join(path, name)
					}
					body, e := os.ReadFile(path)
					must(e)
					if int64(len(body)) != x.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != x.SHA {
						t.Fatal("actual external source pin", key, name)
					}
					if prior[name].SHA == x.SHA {
						continue
					}
					dst, e := w.OpenFile("/"+name, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
					must(e)
					n, e := dst.WriteAt(body, 0)
					must(e)
					if n != len(body) {
						t.Fatal("native source write")
					}
					must(dst.Close())
				}
				// Unrelated native file is not mistaken for an array.
				if f.Stage == 0 {
					note, e := w.OpenFile("/ordinary", os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
					must(e)
					_, e = note.WriteAt([]byte("unrelated native file"), 0)
					must(e)
					must(note.Close())
				}
				root, e = w.Commit()
				must(e)
				must(w.Close())
				s.sealSegments()
				at := "/frame"
				layout := "contiguous"
				if f.Mode == "sparse" {
					at = "/"
					layout = "sparse"
				}
				info, e := s.B2NDInspect(root.Tree, root.Gen, at)
				must(e)
				if info.Tree != root.Tree || info.Generation != root.Gen || info.Commitment != fmt.Sprintf("%x", root.commit) || info.Layout != layout || !slices.Equal(info.Shape, f.Shape) || info.DType != f.Queries[0].Dtype {
					t.Fatal("actual metadata and immutable root", info, f.Shape, f.Dtype)
				}
				if f.Name == "large-opaque" && info.MetadataBytes >= 4096 {
					t.Fatal("opaque header read unnecessarily", info.MetadataBytes)
				}
				for i, q := range f.Queries {
					raw, st, e := s.B2NDRead(context.Background(), root.Tree, root.Gen, at, q.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(raw)) != q.CanonicalSHA || !slices.Equal(st.Shape, q.Shape) || st.Info.Commitment != info.Commitment || st.Bytes != int64(len(raw)) {
						t.Fatal("actual selected canonical bytes", key, f.Stage, q.Region, st)
					}
					// External NumPy verifies scalar, empty, endian, stepped and multi-layout
					// NPY responses; retain one representative selection per stage.
					if i == len(f.Queries)-1 {
						np, st, e := s.B2NDRead(context.Background(), root.Tree, root.Gen, at, q.Region, true)
						must(e)
						path := filepath.Join(run, fmt.Sprintf("%s-%d.npy", key, f.Stage))
						must(os.WriteFile(path, np, 0600))
						npy = append(npy, external{path, q.Dtype, q.CanonicalSHA, q.Shape})
						t.Logf("actual %s stage=%d selected=%d native bytes=%d calls=%d metadata=%d dtype=%s", key, f.Stage, st.Bytes, st.SourceBytes, st.SourceCalls, st.Info.MetadataBytes, st.Info.StoredDType)
					}
				}
				if previous != nil {
					q := prevQueries[1]
					b, st, e := s.B2NDRead(context.Background(), previous.Tree, previous.Gen, at, q.Region, false)
					must(e)
					if fmt.Sprintf("%x", sha256.Sum256(b)) != q.CanonicalSHA || st.Info.Generation != previous.Gen {
						t.Fatal("old immutable selected generation")
					}
				}
				if _, e = s.B2NDInspect(root.Tree, root.Gen, "/ordinary"); e == nil {
					t.Fatal("ordinary file misidentified")
				}
				if _, _, e = s.B2NDRead(context.Background(), root.Tree, root.Gen, at, "999999999:1000000000", false); e == nil {
					t.Fatal("invalid selection admitted")
				}
				ctx, cancel := context.WithCancel(context.Background())
				cancel()
				if _, _, e = s.B2NDRead(ctx, root.Tree, root.Gen, at, f.Queries[0].Region, false); e == nil {
					t.Fatal("cancelled output admitted")
				}
				prior = f.Files
				previous = root
				prevQueries = f.Queries
			}
			v, e := s.Verify(true)
			must(e)
			if !v.OK() {
				t.Fatal(v.Issues)
			}
			if key == "big-endian-contig" {
				must(s.Close())
				s, e = OpenStoreShared(home)
				must(e)
				must(s.Close())
				f := grouping[key][0]
				q := f.Queries[len(f.Queries)-1]
				out := filepath.Join(run, "cli.npy")
				args := []string{"b2nd-read", "-store", home, "-gen", fmt.Sprint(root.Gen), "-box", q.Region, "-npy", "-out", out, root.Tree, "/frame"}
				x, e := json.Marshal(args)
				must(e)
				cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeB2ND2553$")
				cmd.Env = append(os.Environ(), "ZS_B2ND_CLI_2553="+string(x))
				if reply, e := cmd.CombinedOutput(); e != nil {
					t.Fatal("actual native CLI", e, string(reply))
				}
				got, e := os.ReadFile(out)
				must(e)
				if !bytes.HasPrefix(got, []byte("\x93NUMPY")) {
					t.Fatal("actual CLI npy")
				}
				npy = append(npy, external{out, q.Dtype, q.CanonicalSHA, q.Shape})
			}
		})
	}
	b, e = json.MarshalIndent(npy, "", "  ")
	must(e)
	must(os.WriteFile(filepath.Join(run, "external.json"), b, 0600))
	t.Logf("actual public native B2ND external output run %s (%d representative arrays)", run, len(npy))
}
