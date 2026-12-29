package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"testing"
)

func TestBacklogTreePathCLIHelper3938(t *testing.T) {
	if os.Getenv("ZS_TP3938") != "1" {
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
func TestBacklogNativeTreePathCLI3938(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	source, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(dir)
	must(e)
	w, e := s.fileTreeNew()
	must(e)
	path := "/raw-" + string([]byte{255})
	name := "user.raw-" + string([]byte{254})
	sym := "/sym"
	write := func(w *FileTree, b []byte) {
		f, e := w.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0640)
		must(e)
		n, e := f.WriteAt(b, 0)
		must(e)
		if n != len(b) {
			t.Fatal("short")
		}
		must(f.Close())
	}
	b1, b2 := source[:8192], source[8192:16384]
	write(w, b1)
	must(w.SetXattr(path, name, []byte{1, 2, 3}))
	must(w.Symlink(path, sym))
	r, e := w.Commit()
	must(e)
	must(w.Close())
	roots := []*FileTreeRoot{r}
	w, e = s.FileTreeOpen(r.Tree, r.Gen)
	must(e)
	write(w, b2)
	must(w.SetXattr(path, name, []byte{4, 5}))
	r, e = w.Commit()
	must(e)
	must(w.Close())
	roots = append(roots, r)
	w, e = s.FileTreeOpen(r.Tree, r.Gen)
	must(e)
	must(w.Remove(path))
	r, e = w.Commit()
	must(e)
	must(w.Close())
	roots = append(roots, r)
	must(s.Close())
	call := func(a []string) ([]byte, []byte, error) {
		c := exec.Command(os.Args[0], append([]string{"-test.run=^TestBacklogTreePathCLIHelper3938$", "--"}, a...)...)
		c.Env = append(os.Environ(), "ZS_TP3938=1")
		c.Dir = t.TempDir()
		var log bytes.Buffer
		c.Stderr = &log
		v, e := c.Output()
		return v, log.Bytes(), e
	}
	args := []string{"path-history", "-store", dir, "-origin", hex.EncodeToString(roots[0].commit[:]), "-path", path, "-path", sym, "-path", "/missing", "-max-content-bytes", "64K", "-max-events", "20", "-max-output-bytes", "128K"}
	for _, v := range roots {
		args = append(args, "-gen", strconv.FormatUint(v.Gen, 10))
	}
	args = append(args, r.Tree)
	out, log, e := call(args)
	must(e)
	type event struct {
		Generation   uint64
		Path, Digest string
		Raw          []byte `json:"path_base64"`
		TargetRaw    []byte `json:"target_base64"`
		Found        bool
		Info         *struct{ Mode, Type string }
		Xattrs       []struct {
			Raw   []byte `json:"name_base64"`
			Value []byte
		}
	}
	var got []event
	for _, line := range bytes.Split(bytes.TrimSpace(out), []byte("\n")) {
		var v event
		must(json.Unmarshal(line, &v))
		got = append(got, v)
	}
	h1, h2 := sha256.Sum256(b1), sha256.Sum256(b2)
	if len(got) != 5 || got[0].Generation != roots[0].Gen || string(got[0].Raw) != path || !got[0].Found || got[0].Info.Mode != "0640" || got[0].Info.Type != "file" || got[0].Digest != hex.EncodeToString(h1[:]) || len(got[0].Xattrs) != 1 || string(got[0].Xattrs[0].Raw) != name || !bytes.Equal(got[0].Xattrs[0].Value, []byte{1, 2, 3}) {
		t.Fatal("initial", got)
	}
	if got[1].Path != sym || !got[1].Found || string(got[1].TargetRaw) != path || got[1].Digest != "" || got[2].Found || got[2].Info != nil {
		t.Fatal("initial symlink/absence", got)
	}
	if got[3].Generation != roots[1].Gen || got[3].Digest != hex.EncodeToString(h2[:]) || !bytes.Equal(got[3].Xattrs[0].Value, []byte{4, 5}) || got[4].Generation != roots[2].Gen || got[4].Found || got[4].Info != nil {
		t.Fatal("edit and removal", got)
	}
	var stat struct {
		FileTreePathHistoryStats
		OutputBytes int64 `json:"output_bytes"`
	}
	must(json.Unmarshal(bytes.TrimSpace(log), &stat))
	if stat.OutputBytes != int64(len(out)) || stat.Events != 5 || stat.ContentBytes != 16384 {
		t.Fatal("receipt", stat)
	}
	change := func(flag, val string) []string {
		v := append([]string{}, args...)
		for i, x := range v {
			if x == flag {
				v[i+1] = val
				break
			}
		}
		return v
	}
	lines := bytes.SplitAfter(out, []byte("\n"))
	// Exact complete-line accounting and prior prefix preservation.
	v, _, e := call(change("-max-output-bytes", strconv.Itoa(len(lines[0])+len(lines[1]))))
	if e == nil || !bytes.Equal(v, append(append([]byte{}, lines[0]...), lines[1]...)) {
		t.Fatal("output prefix", e)
	}
	v, _, e = call(change("-max-events", "1"))
	if e == nil || !bytes.Equal(v, lines[0]) {
		t.Fatal("event prefix", e)
	}
	v, _, e = call(change("-max-content-bytes", "1"))
	if e == nil || len(v) != 0 {
		t.Fatal("content budget", e)
	}
	v, _, e = call(change("-origin", hex.EncodeToString(r.commit[:])))
	if e == nil || len(v) != 0 {
		t.Fatal("origin mismatch", e)
	}
	t.Logf("actual three generations five exact CLI states, %d logical bytes hashed, %d NDJSON bytes, budgets enforced", stat.ContentBytes, stat.OutputBytes)
}
