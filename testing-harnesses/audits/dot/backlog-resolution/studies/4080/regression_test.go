package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestBacklogNativeORCIntegerCLI4080(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	type group struct {
		Stripe, Column, Group, LogicalWidth, NonNull int
		RowStart, Rows                               int64
		SHA                                          string
	}
	type fixture struct {
		File, SHA string
		Bytes     int64
		Cases     []group
		Data      []byte
	}
	var rec struct{ Files []fixture }
	for _, pair := range [][2]string{{"4075", "ZS4080_MAIN"}, {"4077", "ZS4080_WIDTH"}} {
		var tmp struct{ Files []fixture }
		b, e := os.ReadFile("/tmp/zs-resume/studies/" + pair[0] + "/out/result.json")
		must(e)
		must(json.Unmarshal(b, &tmp))
		for _, f := range tmp.Files {
			f.Data, e = os.ReadFile(filepath.Join(os.Getenv(pair[1]), f.File))
			must(e)
			f.Bytes = int64(len(f.Data))
			for i := range f.Cases {
				if f.Cases[i].LogicalWidth == 0 {
					f.Cases[i].LogicalWidth = 8
				}
			}
			rec.Files = append(rec.Files, f)
		}
	}
	if len(rec.Files) != 10 {
		t.Fatal("fixture count")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	for _, f := range rec.Files {
		b := f.Data
		if int64(len(b)) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA {
			t.Fatal("fixture")
		}
		op := FileTreeOp{Op: "put", Path: "/" + f.File, Data: b}
		must(w.Apply(&op))
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	type selected struct {
		file   string
		size   int64
		q      group
		native ORCIntegerGroup
	}
	var selections []selected
	for _, f := range rec.Files {
		r, e := rd.Open("/" + f.File)
		must(e)
		idx := []int{0, len(f.Cases) - 1}
		for i, q := range f.Cases {
			if q.NonNull == 0 {
				idx = append(idx, i)
				break
			}
		}
		for _, i := range idx {
			q := f.Cases[i]
			{
				lim := ORCFloatGroupLimits{MetadataBytes: 1 << 20, ReadBytes: 16 << 20, DecodedBytes: 32 << 20, Rows: 1 << 20, Entries: 100000}
				got, e := ReadORCIntegerRowGroup(context.Background(), r, f.Bytes, q.Stripe, q.Column, q.Group, lim)
				must(e)
				selections = append(selections, selected{f.File, f.Bytes, q, got})
			}
		}
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(rd.Close())
	must(s.Close())
	commitment := fmt.Sprintf("%x", root.Commitment())
	invoke := func(args ...string) ([]byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogNativeORCIntegerCLIHelper4080$", "--", "orc-integer-group", "-store", dir}, args...)...)
		c.Env = append(os.Environ(), "ZS_ORC4080=1")
		return c.Output()
	}
	makeargs := func(v selected, roothex, output, path string) []string {
		return []string{"-gen", strconv.FormatUint(root.Gen, 10), "-root", roothex, "-stripe", strconv.Itoa(v.q.Stripe), "-column", strconv.Itoa(v.q.Column), "-group", strconv.Itoa(v.q.Group), "-max-metadata-bytes", "1M", "-max-read-bytes", "16M", "-max-decoded-bytes", "32M", "-max-rows", "1048576", "-max-entries", "100000", "-max-output-bytes", output, root.Tree, path}
	}
	for i, v := range selections {
		a := makeargs(v, commitment, "1M", "/"+v.file)
		b, e := invoke(a...)
		must(e)
		var got treeORCIntegerGroupReceipt
		must(json.Unmarshal(b, &got))
		valid, e := base64.StdEncoding.DecodeString(got.Validity)
		must(e)
		values, e := base64.StdEncoding.DecodeString(got.Values)
		must(e)
		h := sha256.New()
		h.Write(valid)
		h.Write(values)
		if got.Tree != root.Tree || got.Generation != root.Gen || got.Root != commitment || got.Path != "/"+v.file || got.FileBytes != v.size || got.Stripe != v.q.Stripe || got.Column != v.q.Column || got.Group != v.q.Group || got.FirstRow != v.q.RowStart || got.Rows != v.q.Rows || got.Width != v.q.LogicalWidth || got.MetadataRead != v.native.MetadataRead || got.DataRead != v.native.DataRead || got.DataDecoded != v.native.DataDecoded || len(values) != v.q.NonNull*8 || fmt.Sprintf("%x", h.Sum(nil)) != v.q.SHA {
			t.Fatal("CLI identity/witness", v.file, v.q)
		}
		if i == 0 {
			exact, e := invoke(makeargs(v, commitment, strconv.Itoa(len(b)), "/"+v.file)...)
			must(e)
			if string(exact) != string(b) {
				t.Fatal("exact output cap")
			}
			for _, a := range [][]string{makeargs(v, commitment, strconv.Itoa(len(b)-1), "/"+v.file), makeargs(v, strings.Repeat("0", 64), "1M", "/"+v.file), makeargs(v, commitment, "1M", "/absent.orc"), makeargs(v, commitment, "1", "/"+v.file)} {
				bad, e := invoke(a...)
				if e == nil || len(bad) != 0 {
					t.Fatal("refusal output", e, len(bad))
				}
			}
		}
	}
	t.Logf("actual offline CLI selections=%d sources=%d exact source witness and direct native receipts", len(selections), len(rec.Files))
}
func TestBacklogNativeORCIntegerCLIHelper4080(t *testing.T) {
	if os.Getenv("ZS_ORC4080") != "1" {
		return
	}
	for i, x := range os.Args {
		if x == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
