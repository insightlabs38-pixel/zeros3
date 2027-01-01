package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type n5TestQuery5259 struct {
	Lo, Hi        []int64
	SHA           string `json:"sha256"`
	Logical       int64  `json:"logical_chunk_bytes"`
	Bytes, Chunks int64
}
type n5TestReport5259 struct {
	Label, Kind string
	Shape       []int64
	Whole       string `json:"whole_sha"`
	Java        string `json:"logical_sha"`
	Missing     int
	Queries     []n5TestQuery5259
}

func TestN5Native5259(t *testing.T) {
	rootPath := os.Getenv("ZS_ROOT_N5_5259")
	cases := []struct {
		study, dir  string
		java, types bool
	}{{"5254", os.Getenv("ZS_N5_TS_5259"), false, false}, {"5255", os.Getenv("ZS_N5_JAVA_5259"), true, false}, {"5258", os.Getenv("ZS_N5_TYPES_5259"), false, true}}
	total, full := 0, 0
	for _, c := range cases {
		b, e := os.ReadFile(filepath.Join(rootPath, "studies", c.study, "out/reference.json"))
		if e != nil {
			t.Fatal(e)
		}
		var rows []n5TestReport5259
		if e = json.Unmarshal(b, &rows); e != nil {
			t.Fatal(e)
		}
		db := t.TempDir()
		s, e := OpenStore(db)
		if e != nil {
			t.Fatal(e)
		}
		root, e := s.FileTreeCreate()
		if e != nil {
			t.Fatal(e)
		}
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.SyncDir(c.dir, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
			t.Fatal(e)
		}
		root, e = w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		w.Close()
		rd, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		for _, v := range rows {
			label, hash := v.Label, v.Whole
			if c.java {
				label = v.Kind + "/data"
				hash = v.Java
			}
			b, p, e := rd.N5Read(label, N5ReadOptions{})
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != hash || p.ResultSHA256 != hash || p.TreeGeneration != root.Gen || p.TreeCommitment != fmt.Sprintf("%x", root.commit) || !c.types && p.MissingChunks != int64(v.Missing) {
				t.Fatal("whole", label, p, e)
			}
			full++
			for _, q := range v.Queries {
				data, receipt, e := rd.N5Read(label, N5ReadOptions{From: q.Lo, To: q.Hi})
				cost := q.Logical
				if c.java {
					cost = q.Bytes
				}
				if e != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != q.SHA || !c.types && (receipt.EncodedBytes != cost || receipt.Chunks != q.Chunks) {
					t.Fatal("query", label, q, receipt, e)
				}
				total++
			}
			t.Logf("%s %s whole=%d queries=%d encoded=%d decoded=%d missing=%d", c.study, label, len(b), len(v.Queries), p.EncodedBytes, p.DecodedBytes, p.MissingChunks)
		}
		first := rows[0].Label
		if c.java {
			first = rows[0].Kind + "/data"
		}
		original, p, e := rd.N5Read(first, N5ReadOptions{})
		if e != nil {
			t.Fatal(e)
		}
		options := N5ReadOptions{MaxInputBytes: p.MetadataBytes + p.EncodedBytes, MaxDecodedBytes: p.DecodedBytes, MaxResultBytes: p.ResultBytes, MaxChunks: p.Chunks}
		if got, _, e := rd.N5Read(first, options); e != nil || !bytes.Equal(got, original) {
			t.Fatal("exact budgets", e)
		}
		for _, o := range []N5ReadOptions{{MaxInputBytes: p.MetadataBytes + p.EncodedBytes - 1}, {MaxDecodedBytes: p.DecodedBytes - 1}, {MaxResultBytes: p.ResultBytes - 1}, {MaxChunks: p.Chunks - 1}, {From: []int64{-1}, To: []int64{1}}} {
			if got, _, e := rd.N5Read(first, o); e == nil || got != nil {
				t.Fatal("one-under or invalid bounds accepted", o)
			}
		}
		if p.MissingChunks > 0 {
			if _, _, e := rd.N5Read(first, N5ReadOptions{RequireStored: true}); e == nil {
				t.Fatal("strict missing")
			}
		}
		empty := make([]int64, len(p.Dimensions))
		if b, _, e := rd.N5Read(first, N5ReadOptions{From: empty, To: empty}); e != nil || len(b) != 0 {
			t.Fatal("empty selection", e)
		}
		w, e = s.FileTreeOpen(root.Tree, root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if e = w.Remove(first + "/attributes.json"); e != nil {
			t.Fatal(e)
		}
		head, e := w.Commit()
		if e != nil {
			t.Fatal(e)
		}
		w.Close()
		if b, _, e := rd.N5Read(first, N5ReadOptions{}); e != nil || !bytes.Equal(b, original) {
			t.Fatal("old pinned root", e)
		}
		nr, e := s.FileTreeOpenReader(head.Tree, head.Gen)
		if e != nil {
			t.Fatal(e)
		}
		if _, _, e = nr.N5Read(first, N5ReadOptions{}); e == nil {
			t.Fatal("new metadata missing")
		}
		nr.Close()
		rd.Close()
		if e = s.Close(); e != nil {
			t.Fatal(e)
		}
		cmd := exec.Command(os.Args[0], "-test.run", "^TestN5CLIHelper5259$", "--", "--store", db, "--gen", fmt.Sprint(root.Gen), root.Tree, first)
		cmd.Env = append(os.Environ(), "ZS_N5_5259_CLI=1")
		cli, e := cmd.Output()
		if e != nil || !bytes.Equal(cli, original) {
			t.Fatal("native CLI", e, len(cli))
		}
	}
	if total != 840 || full != 26 {
		t.Fatal(total, full)
	}
	t.Logf("real native N5 full=%d selected=%d", full, total)
}
func TestN5CLIHelper5259(t *testing.T) {
	if os.Getenv("ZS_N5_5259_CLI") == "" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runTree(append([]string{"n5-read"}, os.Args[i+1:]...))
			os.Exit(0)
		}
	}
	os.Exit(2)
}
