package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestBacklogNativeVersionedGPTCLI1709(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	d := t.TempDir()
	root := filepath.Join(d, "store")
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("fixture"))
	src, e := os.ReadFile("/tmp/zs-base207/zeros3.go")
	ok(e)
	a, b := src[:1<<20], src[1<<20:2<<20]
	oldObj, e := s.PutObject("fixture", "part", a, "", nil)
	ok(e)
	ok(s.Close())
	plan := imageGPTPlan{Version: 1, Size: 12 << 20, Sector: 512, Partitions: []imageGPTPartition{{Start: 1 << 20, Length: int64(len(a)), Type: "0fc63daf-8483-4772-8e79-3d69d8477de4", Name: "system", Source: &ComposeSource{Bucket: "fixture", Key: "part", ETag: oldObj.etag}}}}
	run := func(p imageGPTPlan, wantOK bool) imageGPTResult {
		path := filepath.Join(d, "plan.json")
		raw, e := json.Marshal(p)
		ok(e)
		ok(os.WriteFile(path, raw, 0600))
		cmd := exec.Command(os.Args[0], "-test.run=^TestBacklogNativeVersionedGPTCLIChild1709$", "--", "gpt", "-store", root, path)
		cmd.Env = append(os.Environ(), "ZEROS3_GPT_VERSIONED_CLI_1709=1")
		out, e := cmd.CombinedOutput()
		if !wantOK {
			if e == nil {
				t.Fatal("stale plan accepted")
			}
			return imageGPTResult{}
		}
		if e != nil {
			t.Fatalf("CLI %v %s", e, out)
		}
		var got imageGPTResult
		ok(json.Unmarshal(out, &got))
		return got
	}
	first := run(plan, true)
	if first.Generation != 1 || first.Volume == "" || first.Layout.DiskGUID == "" || first.Layout.Partitions[0].GUID == "" {
		t.Fatal("CLI generated identity")
	}
	s, e = OpenStore(root)
	ok(e)
	newObj, e := s.PutObject("fixture", "part", b, "", nil)
	ok(e)
	ok(s.Close())
	next := first.Layout
	next.Volume, next.Expect = first.Volume, first.Generation
	next.Partitions[0].Source = &ComposeSource{Bucket: "fixture", Key: "part", ETag: newObj.etag}
	next.Partitions[0].Attributes = "0x8000000000000001"
	_, request, e := imageGPTMake(next)
	ok(e)
	expected := make([]byte, next.Size)
	copy(expected, request.Ranges[0].Data)
	copy(expected[next.Size-int64(len(request.Ranges[len(request.Ranges)-1].Data)):], request.Ranges[len(request.Ranges)-1].Data)
	copy(expected[next.Partitions[0].Start:], b)
	hash := sha256.Sum256(expected)
	next.SHA256 = hex.EncodeToString(hash[:])
	second := run(next, true)
	if second.Generation != 2 || second.Volume != first.Volume || second.Layout.DiskGUID != first.Layout.DiskGUID || second.Layout.Partitions[0].GUID != first.Layout.Partitions[0].GUID {
		t.Fatal("stable IDs")
	}
	run(next, false)
	s, e = OpenStore(root)
	ok(e)
	defer s.Close()
	gens, e := s.VolumeGenerations(first.Volume)
	ok(e)
	if len(gens) != 2 {
		t.Fatal("stale update advanced")
	}
	rd, e := s.VolumeOpenReader(first.Volume, 2)
	ok(e)
	full, e := io.ReadAll(io.NewSectionReader(rd, 0, next.Size))
	ok(e)
	ok(rd.Close())
	if !bytes.Equal(full, expected) {
		t.Fatal("whole exact CLI generation")
	}
	vr, e := s.Verify(true)
	ok(e)
	if !vr.OK() {
		t.Fatal(vr.Issues)
	}
	t.Logf("gpt1709 CLI gen1->2 stable root, stale refused, %d bytes exact SHA%x", len(full), hash)
}
func TestBacklogNativeVersionedGPTCLIChild1709(t *testing.T) {
	if os.Getenv("ZEROS3_GPT_VERSIONED_CLI_1709") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runImage(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal(fmt.Sprint(os.Args))
}
