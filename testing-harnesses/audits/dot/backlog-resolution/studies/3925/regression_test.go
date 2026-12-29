package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func TestBacklogTreeProofCLIHelper3925(t *testing.T) {
	if os.Getenv("ZS_TP3925") != "1" {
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
func TestBacklogNativeTreeProofCLI3925(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	data, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	rawPath := "/nonutf8-" + string([]byte{255})
	for _, path := range []string{"/source:with:colon", rawPath} {
		f, e := w.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(data[:1<<20], 0)
		must(e)
		if n != 1<<20 {
			t.Fatal("short write")
		}
		must(f.Close())
	}
	root, e := w.Commit()
	must(e)
	must(w.Close())
	must(s.Close())
	q := []FileTreeProofRange{{"/source:with:colon", 512, 8192}, {rawPath, 1<<20 - 512, 1024}, {"/absent", 0, 8192}, {"/source:with:colon", 4096, 0}}
	want := append(bytes.Clone(data[512:512+8192]), data[1<<20-512:1<<20]...)
	call := func(input []byte, flags ...string) ([]byte, []byte, error) {
		a := append([]string{"-test.run=^TestBacklogTreeProofCLIHelper3925$", "--"}, flags...)
		c := exec.Command(os.Args[0], a...)
		c.Env = append(os.Environ(), "ZS_TP3925=1")
		c.Dir = t.TempDir()
		var stderr bytes.Buffer
		c.Stderr = &stderr
		if input != nil {
			c.Stdin = bytes.NewReader(input)
		}
		out, e := c.Output()
		return out, stderr.Bytes(), e
	}
	ranges := []string{}
	for _, r := range q {
		ranges = append(ranges, "-range", fmt.Sprintf("%s:%d:%d", r.Path, r.Off, r.Len))
	}
	gen := strconv.FormatUint(root.Gen, 10)
	commit := hex.EncodeToString(root.commit[:])
	flags := append([]string{"proof", "-store", dir, "-gen", gen, "-max-wire", "8M", "-max-output", "32K"}, ranges...)
	flags = append(flags, root.Tree)
	wire, log, e := call(nil, flags...)
	must(e)
	var receipt struct {
		Tree, Commitment string
		Generation       uint64
		Wire             int `json:"wire_bytes"`
	}
	must(json.Unmarshal(bytes.TrimSpace(log), &receipt))
	if receipt.Tree != root.Tree || receipt.Commitment != commit || receipt.Generation != root.Gen || receipt.Wire != len(wire) {
		t.Fatal("producer receipt")
	}
	s, e = OpenStore(dir)
	must(e)
	must(s.FileTreeDelete(root.Tree))
	must(s.Close())
	vf := append([]string{"proof-verify", "-gen", gen, "-commit", commit, "-max-wire", "8M", "-max-output", "32K"}, ranges...)
	vf = append(vf, root.Tree)
	out, log, e := call(wire, vf...)
	must(e)
	if !bytes.Equal(out, want) {
		t.Fatal("offline result")
	}
	var vr struct {
		Tree, Commitment string
		Generation       uint64
		Ranges           []struct {
			Path    string
			PathRaw []byte `json:"path_base64"`
			Found   bool
			Bytes   int
		}
	}
	must(json.Unmarshal(bytes.TrimSpace(log), &vr))
	if vr.Tree != root.Tree || vr.Commitment != commit || vr.Generation != root.Gen || len(vr.Ranges) != 4 || vr.Ranges[0].Bytes != 8192 || vr.Ranges[1].Bytes != 512 || string(vr.Ranges[1].PathRaw) != rawPath || vr.Ranges[2].Found || !vr.Ranges[3].Found || vr.Ranges[3].Bytes != 0 {
		t.Fatal("ordered receipt", string(log))
	}
	file := filepath.Join(t.TempDir(), "proof.bin")
	must(os.WriteFile(file, wire, 0600))
	ff := append([]string{}, vf[:len(vf)-1]...)
	ff = append(ff, "-proof", file, root.Tree)
	out, _, e = call(nil, ff...)
	must(e)
	if !bytes.Equal(out, want) {
		t.Fatal("proof file")
	}
	bad := append([]string{}, vf...)
	for i, a := range bad {
		if a == "-commit" {
			bad[i+1] = fmt.Sprintf("%064x", 1)
		}
	}
	if out, _, e = call(wire, bad...); e == nil || len(out) != 0 {
		t.Fatal("untrusted root")
	}
	if out, _, e = call(wire[:len(wire)-1], vf...); e == nil || len(out) != 0 {
		t.Fatal("truncation")
	}
	t.Logf("actual source retired tree file/stdin proof=%d selected=%d ordered paths including colon, raw path and absence", len(wire), len(want))
}
