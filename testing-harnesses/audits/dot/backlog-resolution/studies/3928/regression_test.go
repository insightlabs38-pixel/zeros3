package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
)

func TestBacklogTreeMetadataCLIHelper3928(t *testing.T) {
	if os.Getenv("ZS_TM3928") != "1" {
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
func TestBacklogNativeTreeMetadataCLI3928(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	_, e = w.SyncDir("/workspace/scratch/59970b1bf780/zs-workset3718/source", "/", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	must(e)
	rawPath := "/raw:part-" + string([]byte{255})
	rawName := "user.raw-" + string([]byte{254})
	target := rawPath
	f, e := w.OpenFile(rawPath, os.O_CREATE|os.O_WRONLY, 0600)
	must(e)
	_, e = f.WriteAt([]byte("actual content"), 0)
	must(e)
	must(f.Close())
	must(w.SetXattr(rawPath, rawName, []byte{1, 2, 3, 4}))
	must(w.Symlink(target, "/raw-symlink"))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	entries, e := rd.ReadDir("/")
	must(e)
	n := len(entries)
	must(rd.Close())
	must(s.Close())
	call := func(input []byte, flags ...string) ([]byte, []byte, error) {
		a := append([]string{"-test.run=^TestBacklogTreeMetadataCLIHelper3928$", "--"}, flags...)
		c := exec.Command(os.Args[0], a...)
		c.Env = append(os.Environ(), "ZS_TM3928=1")
		c.Dir = t.TempDir()
		var stderr bytes.Buffer
		c.Stderr = &stderr
		if input != nil {
			c.Stdin = bytes.NewReader(input)
		}
		out, e := c.Output()
		return out, stderr.Bytes(), e
	}
	scopes := []string{"-scope", rawPath + ":xattrs", "-scope", "/raw-symlink:stat", "-scope", "/missing:stat", "-scope", "/:list"}
	gen := strconv.FormatUint(root.Gen, 10)
	commit := hex.EncodeToString(root.commit[:])
	flags := append([]string{"metadata-proof", "-store", dir, "-gen", gen, "-max-wire", "8M", "-max-rows", "4096", "-max-variable", "256K"}, scopes...)
	flags = append(flags, root.Tree)
	proof, log, e := call(nil, flags...)
	must(e)
	var rec struct {
		Tree, Commitment string
		Generation       uint64
		Wire             int `json:"wire_bytes"`
	}
	must(json.Unmarshal(bytes.TrimSpace(log), &rec))
	if rec.Tree != root.Tree || rec.Commitment != commit || rec.Generation != root.Gen || rec.Wire != len(proof) {
		t.Fatal("root receipt")
	}
	s, e = OpenStore(dir)
	must(e)
	must(s.FileTreeDelete(root.Tree))
	must(s.Close())
	vf := append([]string{"metadata-proof-verify", "-gen", gen, "-commit", commit, "-max-wire", "8M", "-max-rows", "4096", "-max-variable", "256K"}, scopes...)
	vf = append(vf, root.Tree)
	out, _, e := call(proof, vf...)
	must(e)
	type info struct {
		Info struct {
			PathRaw []byte `json:"path_base64"`
			Path    string `json:"path"`
		}
		TargetRaw []byte `json:"target_base64"`
	}
	var got struct {
		Tree, Commitment string
		Generation       uint64
		Results          []struct {
			Found  bool
			Stat   *info
			Xattrs []struct {
				NameRaw []byte `json:"name_base64"`
				Value   []byte
			}
			Entries []info
		}
	}
	must(json.Unmarshal(out, &got))
	if got.Tree != root.Tree || got.Commitment != commit || got.Generation != root.Gen || len(got.Results) != 4 || !got.Results[0].Found || got.Results[0].Stat == nil || string(got.Results[0].Stat.Info.PathRaw) != rawPath || len(got.Results[0].Xattrs) != 1 || string(got.Results[0].Xattrs[0].NameRaw) != rawName || !bytes.Equal(got.Results[0].Xattrs[0].Value, []byte{1, 2, 3, 4}) {
		t.Fatal("exact raw stat/xattrs")
	}
	if got.Results[1].Stat == nil || string(got.Results[1].Stat.TargetRaw) != target || got.Results[2].Found || got.Results[2].Stat != nil || len(got.Results[3].Entries) != n {
		t.Fatal("exact target, absence, listing")
	}
	found := false
	for _, v := range got.Results[3].Entries {
		if string(v.Info.PathRaw) == rawPath[1:] {
			found = true
		}
	}
	if !found {
		t.Fatal("raw listing child")
	}
	file := filepath.Join(t.TempDir(), "meta.proof")
	must(os.WriteFile(file, proof, 0600))
	ff := append([]string{}, vf[:len(vf)-1]...)
	ff = append(ff, "-proof", file, root.Tree)
	out2, _, e := call(nil, ff...)
	must(e)
	if !bytes.Equal(out, out2) {
		t.Fatal("file replay")
	}
	bad := append([]string{}, vf...)
	for i, v := range bad {
		if v == "-max-rows" {
			bad[i+1] = "1"
		}
	}
	if v, _, e := call(proof, bad...); e == nil || len(v) != 0 {
		t.Fatal("row budget")
	}
	if v, _, e := call(proof[:len(proof)-1], vf...); e == nil || len(v) != 0 {
		t.Fatal("truncation")
	}
	t.Logf("actual source retired metadata CLI scopes=4 entries=%d wire=%d JSON=%d raw path/xattr/target retained", n, len(proof), len(out))
}
