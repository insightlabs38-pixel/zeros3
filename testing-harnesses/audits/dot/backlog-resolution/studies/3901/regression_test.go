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

func TestBacklogVolumeProofCLIHelper3901(t *testing.T) {
	if os.Getenv("ZS_VP3901") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runVolume(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(2)
}
func TestBacklogNativeVolumeProofCLI3901(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	data, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	store := t.TempDir()
	s, e := OpenStore(store)
	must(e)
	root, e := s.VolumeCreate(24<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	w, e := s.VolumeOpenWriter(root.Volume, root.Gen)
	must(e)
	_, e = w.WriteAt(data[:1<<20], 0)
	must(e)
	_, e = w.WriteAt(data[1<<20:2<<20], 16<<20)
	must(e)
	root, e = w.Commit()
	must(e)
	must(w.Close())
	rd, e := s.VolumeOpenReader(root.Volume, root.Gen)
	must(e)
	var want []byte
	q := []VolumeProofRange{{512, 8192}, {4 << 20, 4096}, {16<<20 + 256, 4096}, {24<<20 - 512, 1024}}
	for _, r := range q {
		b := make([]byte, min(root.Size-r.Off, r.Len))
		n, e := rd.ReadAt(b, r.Off)
		must(e)
		if n != len(b) {
			t.Fatal("stock read")
		}
		want = append(want, b...)
	}
	must(rd.Close())
	must(s.Close())
	call := func(input []byte, flags ...string) ([]byte, []byte, error) {
		a := append([]string{"-test.run=^TestBacklogVolumeProofCLIHelper3901$", "--"}, flags...)
		c := exec.Command(os.Args[0], a...)
		c.Env = append(os.Environ(), "ZS_VP3901=1")
		c.Dir = t.TempDir()
		var stderr bytes.Buffer
		c.Stderr = &stderr
		if input != nil {
			c.Stdin = bytes.NewReader(input)
		}
		out, e := c.Output()
		return out, stderr.Bytes(), e
	}
	gen := strconv.FormatUint(root.Gen, 10)
	commit := hex.EncodeToString(root.commit[:])
	ranges := []string{"-range", "512:8K", "-range", "4M:4K", "-range", "16777472:4K", "-range", "25165312:1K"}
	flags := append([]string{"proof", "-store", store, "-gen", gen, "-max-wire", "8M", "-max-output", "32K"}, ranges...)
	flags = append(flags, root.Volume)
	proof, log, e := call(nil, flags...)
	must(e)
	var receipt struct {
		Volume, Commitment string
		Generation         uint64
		Wire               int `json:"wire_bytes"`
	}
	must(json.Unmarshal(bytes.TrimSpace(log), &receipt))
	if receipt.Volume != root.Volume || receipt.Generation != root.Gen || receipt.Commitment != commit || receipt.Wire != len(proof) {
		t.Fatal("producer receipt", string(log))
	}
	// Remove native source entirely before independent CLI verification; no store argument.
	s, e = OpenStore(store)
	must(e)
	must(s.VolumeDelete(root.Volume))
	must(s.Close())
	vf := append([]string{"proof-verify", "-gen", gen, "-commit", commit, "-max-wire", "8M", "-max-output", "32K"}, ranges...)
	vf = append(vf, root.Volume)
	out, log, e := call(proof, vf...)
	must(e)
	if !bytes.Equal(out, want) {
		t.Fatal("offline CLI stdout")
	}
	var verified struct {
		Volume, Commitment string
		Generation         uint64
		Ranges             []struct {
			Offset, Requested int64
			Bytes             int
			SHA               string `json:"sha256"`
		}
	}
	must(json.Unmarshal(bytes.TrimSpace(log), &verified))
	if verified.Volume != root.Volume || verified.Generation != root.Gen || verified.Commitment != commit || len(verified.Ranges) != len(q) {
		t.Fatal("verification receipt")
	}
	path := filepath.Join(t.TempDir(), "proof.zs")
	must(os.WriteFile(path, proof, 0600))
	ff := append([]string{}, vf[:len(vf)-1]...)
	ff = append(ff, "-proof", path, root.Volume)
	out, _, e = call(nil, ff...)
	must(e)
	if !bytes.Equal(out, want) {
		t.Fatal("proof file path")
	}
	bad := append([]string{}, vf...)
	for i, a := range bad {
		if a == "-commit" {
			bad[i+1] = fmt.Sprintf("%064x", 1)
		}
	}
	if out, _, e = call(proof, bad...); e == nil || len(out) != 0 {
		t.Fatal("untrusted commitment accepted")
	}
	changed := append([]string{}, vf...)
	for i, a := range changed {
		if a == "512:8K" {
			changed[i] = "513:8K"
		}
	}
	if out, _, e = call(proof, changed...); e == nil || len(out) != 0 {
		t.Fatal("changed ordered caller scope")
	}
	cap := append([]string{}, vf...)
	for i, a := range cap {
		if a == "-max-wire" {
			cap[i+1] = strconv.Itoa(len(proof) - 1)
		}
	}
	if out, _, e = call(proof, cap...); e == nil || len(out) != 0 {
		t.Fatal("wire budget accepted")
	}
	if out, _, e = call(proof, "proof-verify", "-gen", gen, "-max-wire", "8M", "-max-output", "32K", root.Volume); e == nil || len(out) != 0 {
		t.Fatal("missing independent trust")
	}
	t.Logf("actual local CLI proof=%d selected=%d exact source-retired stdin/file verification and receipts", len(proof), len(want))
}
