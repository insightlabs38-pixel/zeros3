package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"testing"
)

func TestBacklogNativeALPSelectionCLIHelper3979(t *testing.T) {
	if os.Getenv("ZS_ALP3979") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
func TestBacklogNativeALPSelectionCLI3979(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var receipt struct {
		Files []struct {
			Group                      int
			File, Encoding, Codec, SHA string
			Bytes                      int64
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/3947/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &receipt))
	var scopes struct {
		Scopes []struct{ Group, G, C, Page, Vector, Rows int }
	}
	raw, e = os.ReadFile("/tmp/zs-resume/studies/3952/out/result.json")
	must(e)
	must(json.Unmarshal(raw, &scopes))
	source := os.Getenv("ZS3955_INPUT")
	if source == "" {
		t.Fatal("actual producer")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	paths := map[bool]string{}
	for _, p := range receipt.Files {
		if p.Group != 32768 || p.Encoding != "alp" {
			continue
		}
		b, e := os.ReadFile(filepath.Join(source, p.File))
		must(e)
		if int64(len(b)) != p.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != p.SHA {
			t.Fatal("actual file")
		}
		op := FileTreeOp{Op: "put", Path: "/" + p.File, File: filepath.Join(source, p.File)}
		must(w.Apply(&op))
		paths[p.Codec != "uncompressed"] = op.Path
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	limits := ParquetALPVectorLimits{MaxFooter: 1 << 20, MaxWireRead: 8 << 20, MaxPageBytes: 1 << 20, MaxRowGroups: 32, MaxColumns: 32, MaxChunks: 1024, MaxPages: 4096, MaxHeader: 4096, MaxPageValues: 65536, MaxDecodedBytes: 8 << 20}
	// Explicit multiple pages of two actual column chunks, caller vector order reversed.
	by := map[[3]int][]int{}
	var keys [][3]int
	for _, x := range scopes.Scopes {
		if x.Group != 32768 || x.G != 0 || x.C > 1 {
			continue
		}
		k := [3]int{x.G, x.C, x.Page}
		if _, ok := by[k]; !ok {
			keys = append(keys, k)
		}
		by[k] = append(by[k], x.Vector)
	}
	var requests []ParquetALPPageSelection
	for i := len(keys) - 1; i >= 0; i-- {
		k := keys[i]
		if k[2] > 1 {
			continue
		}
		v := by[k]
		var vv []int
		for j := len(v) - 1; j >= 0; j-- {
			vv = append(vv, v[j])
		}
		requests = append(requests, ParquetALPPageSelection{Group: k[0], Column: k[1], Page: k[2], Vectors: vv})
	}
	if len(requests) < 3 {
		t.Fatal("multi-page selection")
	}
	want := map[bool]ParquetALPSelectionInfo{}
	for _, c := range []bool{false, true} {
		v, e := s.FileTreeReadParquetALPSelection(context.Background(), root.Tree, root.Gen, paths[c], requests, limits)
		must(e)
		want[c] = v
	}
	must(s.Close())
	q := treeALPCLIRequest{Limits: limits, Pages: requests}
	req, e := json.Marshal(q)
	must(e)
	call := func(input []byte, args ...string) ([]byte, []byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogNativeALPSelectionCLIHelper3979$", "--"}, args...)...)
		c.Env = append(os.Environ(), "ZS_ALP3979=1")
		c.Stdin = bytes.NewReader(input)
		var log bytes.Buffer
		c.Stderr = &log
		b, e := c.Output()
		return b, log.Bytes(), e
	}
	commit := root.Commitment()
	argsOf := func(p string, rootHex string, maxIn, maxOut int) []string {
		return []string{"parquet-alp-select", "-store", dir, "-gen", strconv.FormatUint(root.Gen, 10), "-root", rootHex, "-request", "-", "-max-request-bytes", strconv.Itoa(maxIn), "-max-output-bytes", strconv.Itoa(maxOut), root.Tree, p}
	}
	for _, compressed := range []bool{false, true} {
		args := argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(req), 16<<20)
		out, log, e := call(req, args...)
		if e != nil {
			t.Fatal(e, string(log))
		}
		var got treeALPCLIReceipt
		must(json.Unmarshal(out, &got))
		native := want[compressed]
		if got.Tree != root.Tree || got.Generation != root.Gen || got.Root != hex.EncodeToString(commit[:]) || got.Path != paths[compressed] || got.WireRead != native.WireRead || len(got.Pages) != len(native.Pages) {
			t.Fatal("receipt")
		}
		for i, p := range got.Pages {
			n := native.Pages[i]
			if p.WireRead != n.WireRead || len(p.Vectors) != len(n.Vectors) {
				t.Fatal("page")
			}
			for j, v := range p.Vectors {
				x := n.Vectors[j]
				if got.FooterSHA != hex.EncodeToString(x.FooterSHA[:]) || p.Group != x.Group || p.Column != x.Column || p.Page != x.Page || v.Vector != x.Vector || v.Width != x.Width || !reflect.DeepEqual(v.RowIndices, x.RowIndices) || !bytes.Equal(v.Values, x.Values) || v.VectorOffset != x.VectorOffset || v.VectorBytes != x.VectorBytes || v.PageCRCVerified != x.PageCRCVerified || v.PageValues != x.PageValues || v.PageNonNull != x.PageNonNull || v.Compressed != x.Compressed || v.PhysicalPageOffset != x.PhysicalPageOffset || v.PhysicalPageBytes != x.PhysicalPageBytes || v.DecodedPageBytes != x.DecodedPageBytes || v.DecodedVectorOffset != x.DecodedVectorOffset {
					t.Fatal("vector identity")
				}
			}
		}
		exact, log, e := call(req, argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(req), len(out))...)
		if e != nil || !bytes.Equal(exact, out) {
			t.Fatal("exact byte bounds", e, string(log))
		}
		file := filepath.Join(t.TempDir(), "request.json")
		must(os.WriteFile(file, req, 0600))
		fileArgs := argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(req), len(out))
		for i, v := range fileArgs {
			if v == "-request" {
				fileArgs[i+1] = file
				break
			}
		}
		viaFile, log, e := call(nil, fileArgs...)
		if e != nil || !bytes.Equal(viaFile, out) {
			t.Fatal("request file", e, string(log))
		}

		reject := func(input []byte, args []string) {
			b, _, e := call(input, args...)
			if e == nil || len(b) != 0 {
				t.Fatal("invalid emitted response")
			}
		}
		reject(req, argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(req)-1, len(out)))
		reject(req, argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(req), len(out)-1))
		wrong := commit
		wrong[0] ^= 1
		reject(req, argsOf(paths[compressed], hex.EncodeToString(wrong[:]), len(req), len(out)))
		extra := append(append([]byte{}, req...), []byte("{}")...)
		reject(extra, argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(extra), 16<<20))
		unknown := append(append([]byte{}, req[:len(req)-1]...), []byte(",\"unexpected\":true}")...)
		reject(unknown, argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(unknown), 16<<20))

		bad := q
		bad.Limits.MaxWireRead = 1
		b, e := json.Marshal(bad)
		must(e)
		reject(b, argsOf(paths[compressed], hex.EncodeToString(commit[:]), len(b), 16<<20))
		t.Logf("actual CLI compressed=%t pages=%d output=%d sourceRead=%d", compressed, len(got.Pages), len(out), got.WireRead)
	}
}
