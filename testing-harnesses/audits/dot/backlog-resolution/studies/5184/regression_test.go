package main

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestArchiveCompactCLIHelper5184(t *testing.T) {
	if os.Getenv("ZS_CLI_HELPER5184") != "1" {
		return
	}
	i := slices.Index(os.Args, "--")
	if i < 0 || i+1 >= len(os.Args) {
		os.Exit(3)
	}
	runArchive(os.Args[i+1:])
	os.Exit(0)
}
func TestArchiveCompactProduction5184(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	source := filepath.Join(dir, "source")
	s, e := OpenStore(source)
	must(e)
	rt, e := s.RecordsCreate("compact production qualification")
	must(e)
	raw, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5184"), "fixtures/sqlite5003/base.jsonl.gz"))
	must(e)
	gz, e := gzip.NewReader(raw)
	must(e)
	scan := bufio.NewScanner(gz)
	scan.Buffer(make([]byte, 64<<10), 4<<20)
	var ops []RecordOp
	expected := map[string][]byte{}
	for i := 0; i < 2048 && scan.Scan(); i++ {
		var x struct {
			Key   string
			Value *string
		}
		must(json.Unmarshal(scan.Bytes(), &x))
		if x.Value == nil {
			t.Fatal("base tombstone")
		}
		b := []byte(*x.Value)
		expected[x.Key] = b
		ops = append(ops, RecordOp{Op: "put", Key: x.Key, Value: b})
	}
	must(scan.Err())
	must(gz.Close())
	must(raw.Close())
	if len(ops) != 2048 {
		t.Fatal("real fixture")
	}
	sourceFile := filepath.Join(os.Getenv("ZS_ROOT5184"), "owner251/zeros3.go")
	f, e := os.Open(sourceFile)
	must(e)
	b := make([]byte, 256<<10)
	_, e = io.ReadFull(f, b)
	must(e)
	must(f.Close())
	extras := map[string][]byte{"binary-key/\xff": {0xff, 0, 0x80}, "large/actual-owner-source": b, "empty-record": {}}
	for k, v := range extras {
		expected[k] = v
		ops = append(ops, RecordOp{Op: "put", Key: k, Value: v})
	}
	q, e := s.RecordsCommit(rt.ID, &RecordBatch{Expect: rt.Gen, Ops: ops})
	must(e)
	rt = q.Root
	want := rt.commit
	must(s.Close())
	cli := func(args ...string) []byte {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestArchiveCompactCLIHelper5184$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_CLI_HELPER5184=1")
		out, e := cmd.CombinedOutput()
		if e != nil {
			t.Fatal(args, e, string(out))
		}
		return out
	}
	refuse := func(args ...string) {
		cmd := exec.Command(os.Args[0], append([]string{"-test.run", "^TestArchiveCompactCLIHelper5184$", "--"}, args...)...)
		cmd.Env = append(os.Environ(), "ZS_CLI_HELPER5184=1")
		out, e := cmd.CombinedOutput()
		if e == nil {
			t.Fatal("expected refusal", args, string(out))
		}
	}
	oldBin := os.Getenv("ZS_OLD_ARCHIVE5184")
	if oldBin == "" {
		t.Fatal("exact old native binary required")
	}
	root := fmt.Sprintf("%s@%d", rt.ID, rt.Gen)
	compact := filepath.Join(dir, "compact.tar")
	legacy := filepath.Join(dir, "legacy.tar")
	cli("create", "-store", source, "-records", root, "-compression", "gzip", "-records-catalog-tree", "-plan")
	cli("create", "-store", source, "-records", root, "-compression", "gzip", "-records-catalog-tree", "-out", compact)
	cli("verify", compact)
	cli("create", "-store", source, "-records", root, "-compression", "gzip", "-out", legacy)
	cli("verify", legacy)
	refuse("create", "-endpoint", "http://127.0.0.1:1", "-records", root, "-records-catalog-tree", "-plan")
	out, e := exec.Command(oldBin, "archive", "inspect", compact).CombinedOutput()
	if e == nil || !strings.Contains(string(out), "features this build does not know") {
		t.Fatal("old native feature gate", e, string(out))
	}
	oldArc := filepath.Join(dir, "old-native-ordinary.tar")
	if b, e := exec.Command(oldBin, "archive", "create", "-store", source, "-records", root, "-compression", "gzip", "-out", oldArc).CombinedOutput(); e != nil {
		t.Fatal("old ordinary create", e, string(b))
	}
	priorBytes, e := os.ReadFile(oldArc)
	must(e)
	legacyBytes, e := os.ReadFile(legacy)
	must(e)
	if !bytes.Equal(priorBytes, legacyBytes) {
		t.Fatal("ordinary archive wire changed")
	}
	out, e = exec.Command(oldBin, "archive", "verify", legacy).CombinedOutput()
	if e != nil {
		t.Fatal("old native legacy", e, string(out))
	}
	cf, e := os.Stat(compact)
	must(e)
	lf, e := os.Stat(legacy)
	must(e)
	if cf.Size() >= lf.Size() {
		t.Fatal("no compact gain")
	}
	// Independent bundled Python logical extraction and legacy reader refusal.
	py := filepath.Join(dir, "new.py")
	oldPy := filepath.Join(dir, "old.py")
	pf, e := os.Open(compact)
	must(e)
	tr := tar.NewReader(pf)
	found := false
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		must(e)
		if strings.HasSuffix(h.Name, "/zs3archive.py") {
			b, e := io.ReadAll(tr)
			must(e)
			must(os.WriteFile(py, b, 0600))
			found = true
			break
		}
	}
	must(pf.Close())
	if !found {
		t.Fatal("embedded compact reader absent")
	}
	orig, e := os.ReadFile(sourceFile)
	must(e)
	mark := []byte("const archiveReader = `")
	i := bytes.Index(orig, mark)
	if i < 0 {
		t.Fatal("old source reader")
	}
	orig = orig[i+len(mark):]
	i = bytes.IndexByte(orig, '`')
	if i < 0 {
		t.Fatal("old reader end")
	}
	must(os.WriteFile(oldPy, orig[:i], 0600))
	pyRun := func(args ...string) []byte {
		b, e := exec.Command("python3", args...).CombinedOutput()
		if e != nil {
			t.Fatal(args, e, string(b))
		}
		return b
	}
	pyRun(py, "verify", compact)
	jsonl := filepath.Join(dir, "records.jsonl")
	pyRun(py, "extract", compact, "-r", root, "-o", jsonl)
	out, e = exec.Command("python3", oldPy, "list", compact).CombinedOutput()
	if e == nil || !strings.Contains(string(out), "newer reader") {
		t.Fatal("old Python gate", e, string(out))
	}
	pyRun(oldPy, "verify", legacy)
	jf, e := os.Open(jsonl)
	must(e)
	sc := bufio.NewScanner(jf)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	seen := map[string]bool{}
	for sc.Scan() {
		var r struct {
			Key   string `json:"key_base64"`
			Value string `json:"value_base64"`
		}
		must(json.Unmarshal(sc.Bytes(), &r))
		k, e := base64.StdEncoding.DecodeString(r.Key)
		must(e)
		v, e := base64.StdEncoding.DecodeString(r.Value)
		must(e)
		w, ok := expected[string(k)]
		if !ok || seen[string(k)] || !bytes.Equal(v, w) {
			t.Fatal("Python values")
		}
		seen[string(k)] = true
	}
	must(sc.Err())
	must(jf.Close())
	if len(seen) != len(expected) {
		t.Fatal("Python coverage")
	}
	// Native compact view, independent normal import and native records transfer.
	bundle, e := openBundles([]string{compact}, false)
	must(e)
	br, e := bundle.RecordsOpen(rt.ID, rt.Gen)
	must(e)
	if br.root.commit != want {
		t.Fatal("bundle root")
	}
	for k, v := range expected {
		got, ok, e := br.Get(k)
		must(e)
		if !ok || !bytes.Equal(got, v) {
			t.Fatal("bundle read", k)
		}
	}
	must(br.Close())
	a := bundle.bundles.archives[0]
	spool := bundle.bundles.derived.f.Name()
	var wire bytes.Buffer
	_, e = bundle.RecordsExport(&wire, rt.ID, 0, rt.Gen)
	must(e)
	x, e := OpenStore(t.TempDir())
	must(e)
	_, e = x.RecordsImport(bytes.NewReader(wire.Bytes()), false)
	must(e)
	check := func(dst *Store) {
		rd, e := dst.RecordsOpen(rt.ID, rt.Gen)
		must(e)
		if rd.root.commit != want || !bytes.Equal(rd.root.raw, rt.raw) {
			t.Fatal("exact native root")
		}
		for k, v := range expected {
			got, ok, e := rd.Get(k)
			must(e)
			if !ok || !bytes.Equal(got, v) {
				t.Fatal("native imported row")
			}
		}
		must(rd.Close())
	}
	check(x)
	must(x.Close())
	dstPath := filepath.Join(dir, "imported")
	cli("import", "-store", dstPath, compact)
	dst, e := OpenStore(dstPath)
	must(e)
	check(dst)
	must(dst.Close())
	back := filepath.Join(dir, "ordinary-from-compact.tar")
	cli("create", "-from", compact, "-records", root, "-out", back, "-compression", "gzip")
	cli("verify", back)
	if b, e := exec.Command(oldBin, "archive", "verify", back).CombinedOutput(); e != nil {
		t.Fatal("legacy re-export", e, string(b))
	}
	// Actual local member repair from a damaged test copy, exact native archive.
	original, e := os.ReadFile(compact)
	must(e)
	damaged := bytes.Clone(original)
	for _, r := range a.blocks {
		if r.stored > 0 {
			damaged[r.off] ^= 1
			break
		}
	}
	if bytes.Equal(damaged, original) {
		t.Fatal("no local damaged member")
	}
	bad := filepath.Join(dir, "copy-damaged.tar")
	must(os.WriteFile(bad, damaged, 0600))
	repaired := filepath.Join(dir, "repaired.tar")
	_, n, e := repairArchive([]string{bad, compact}, repaired)
	must(e)
	if n == 0 {
		t.Fatal("repair not exercised")
	}
	got, e := os.ReadFile(repaired)
	must(e)
	if !bytes.Equal(got, original) {
		t.Fatal("repair identity")
	}
	cli("verify", repaired)
	// Real independent media: a catalogue-only mount can inspect and plan,
	// then two surviving columns must recover the selected records exactly.
	mediaDirs := []string{filepath.Join(dir, "m0"), filepath.Join(dir, "m1"), filepath.Join(dir, "m2")}
	for _, d := range mediaDirs {
		must(os.MkdirAll(d, 0700))
	}
	ms, e := writeMedia(compact, 2, 1, mediaDirs, "compact records media")
	must(e)
	if len(ms.Media) != 3 || ms.Bootstrap <= 0 {
		t.Fatal("media geometry", ms)
	}
	cli("inspect", ms.Media[0])
	cli("recall", "-plan", "-records", root, ms.Media[0])
	job := filepath.Join(dir, "recall-job")
	cli("recall", "-job", job, "-records", root, "-lost", "1", ms.Media[0])
	var status RecallStatus
	must(json.Unmarshal(cli("recall", "-job", job, ms.Media[2]), &status))
	if status.Status != "complete" {
		t.Fatal("recall", status)
	}
	recalled := filepath.Join(dir, "recalled")
	cli("import", "-store", recalled, job)
	rm, e := OpenStore(recalled)
	must(e)
	check(rm)
	must(rm.Close())
	t.Logf("actual three-media selective recall exact, bootstrap=%d staged=%d rebuilt=%d", ms.Bootstrap, status.Staged, status.Rebuilt)
	// Verify local derived spool is owned by this view and released on close.
	must(closeBundles(bundle))
	if _, e = os.Stat(spool); !os.IsNotExist(e) {
		t.Fatal("derived spool leak", e)
	}
	t.Logf("actual_records=%d legacy_bytes=%d compact_bytes=%d exact_native_legacy_python_repair_transfer=true archive_sha=%x", len(expected), lf.Size(), cf.Size(), sha256.Sum256(original))
}
