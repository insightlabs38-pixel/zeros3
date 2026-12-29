package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"testing"
)

func TestBacklogTreeAliasCLIHelper3936(t *testing.T) {
	if os.Getenv("ZS_TA3936") != "1" {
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
func TestBacklogNativeTreeAliasCLI3936(t *testing.T) {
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
	must(w.Mkdir("/d", 0700))
	write := func(w *FileTree, p string) {
		f, e := w.OpenFile(p, os.O_CREATE|os.O_WRONLY, 0600)
		must(e)
		n, e := f.WriteAt(source[:65536], 0)
		must(e)
		if n != 65536 {
			t.Fatal("short write")
		}
		must(f.Close())
	}
	write(w, "/d/file")
	root, e := w.Commit()
	must(e)
	must(w.Close())
	base := root
	rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
	must(e)
	info, e := rd.Stat("/d/file")
	must(e)
	must(rd.Close())
	rawPath := "/raw-" + string([]byte{255})
	roots := []*FileTreeRoot{root}
	for g := 1; g <= 4; g++ {
		w, e = s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		switch g {
		case 1:
			must(w.Link("/d/file", rawPath))
		case 2:
			must(w.Rename("/d", "/moved"))
		case 3:
			must(w.Remove("/moved/file"))
			must(w.Remove(rawPath))
		case 4:
			write(w, "/moved/file")
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		roots = append(roots, root)
	}
	req, e := revertRequest(TransactionRoot{Tree: root.Tree, Expect: root.Gen}, base.Gen)
	must(e)
	_, e = s.Transact(context.Background(), req)
	must(e)
	root, e = s.FileTreeRootAt(root.Tree, 0)
	must(e)
	roots = append(roots, root)
	must(s.Close())
	call := func(args ...string) ([]byte, []byte, error) {
		a := append([]string{"-test.run=^TestBacklogTreeAliasCLIHelper3936$", "--"}, args...)
		cmd := exec.Command(os.Args[0], a...)
		cmd.Env = append(os.Environ(), "ZS_TA3936=1")
		cmd.Dir = t.TempDir()
		var err bytes.Buffer
		cmd.Stderr = &err
		out, e := cmd.Output()
		return out, err.Bytes(), e
	}
	flags := []string{"alias-history", "-store", dir, "-origin", hex.EncodeToString(base.commit[:]), "-inode", strconv.FormatUint(info.Ino, 10), "-max-events", "10", "-max-alias-bytes", "16K"}
	for _, r := range roots {
		flags = append(flags, "-gen", strconv.FormatUint(r.Gen, 10))
	}
	flags = append(flags, base.Tree)
	output, stderr, e := call(flags...)
	must(e)
	type ev struct {
		Generation uint64
		Ino        uint64 `json:"inode"`
		Aliases    []struct {
			Path string
			Raw  []byte `json:"path_base64"`
		}
	}
	var events []ev
	for _, l := range bytes.Split(bytes.TrimSpace(output), []byte("\n")) {
		var v ev
		must(json.Unmarshal(l, &v))
		events = append(events, v)
	}
	if len(events) != 5 || events[0].Generation != roots[0].Gen || events[1].Generation != roots[1].Gen || events[2].Generation != roots[2].Gen || events[3].Generation != roots[3].Gen || events[4].Generation != roots[5].Gen {
		t.Fatal("exact event generations", events)
	}
	if len(events[0].Aliases) != 1 || events[0].Aliases[0].Path != "d/file" || len(events[1].Aliases) != 2 || string(events[1].Aliases[1].Raw) != rawPath[1:] || len(events[2].Aliases) != 2 || events[2].Aliases[0].Path != "moved/file" || len(events[3].Aliases) != 0 || events[4].Aliases[0].Path != "d/file" {
		t.Fatal("exact aliases", events)
	}
	var stat FileTreeAliasHistoryStats
	must(json.Unmarshal(bytes.TrimSpace(stderr), &stat))
	if stat.Events != 5 {
		t.Fatal("receipt", stat)
	}
	limited := append([]string{}, flags...)
	for i, v := range limited {
		if v == "-max-events" {
			limited[i+1] = "2"
		}
	}
	partial, _, e := call(limited...)
	if e == nil || len(bytes.Split(bytes.TrimSpace(partial), []byte("\n"))) != 2 {
		t.Fatal("partial budget prefix")
	}
	wrong := append([]string{}, flags...)
	for i, v := range wrong {
		if v == "-origin" {
			wrong[i+1] = hex.EncodeToString(root.commit[:])
		}
	}
	if output, _, e = call(wrong...); e == nil || len(output) != 0 {
		t.Fatal("wrong origin prefix")
	}
	t.Logf("actual six roots five alias CLI events exact, raw path and partial prefix")
}
