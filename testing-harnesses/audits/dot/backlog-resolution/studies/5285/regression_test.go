package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

type zsfQuery5285 struct {
	Offset, Length int64
	SHA            string `json:"sha256"`
}
type zsfCase5285 struct {
	Label               string
	Size, Plain         int64
	SHA                 string
	Frames, Skip, Empty int64
	Checks              bool
	Queries             []zsfQuery5285
}
type zsfShort5285 struct{}

func (zsfShort5285) Write(p []byte) (int, error) { return 0, nil }
func TestZstdSeekableNative5285(t *testing.T) {
	base := os.Getenv("ZS_ROOT5285")
	read := func(p string, v any) {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(base, p))
		if e != nil {
			t.Fatal(e)
		}
		if e = json.Unmarshal(b, v); e != nil {
			t.Fatal(e)
		}
	}
	var refs []struct {
		Label   string
		Bytes   int64
		SHA     string `json:"sha256"`
		Queries []zsfQuery5285
		Arms    []struct {
			Frame  int64
			Checks int
			Bytes  int64
			Rows   []json.RawMessage
		}
	}
	read("studies/5282/out/reference.json", &refs)
	var cases []zsfCase5285
	for _, x := range refs {
		for _, a := range x.Arms {
			if a.Frame == 262144 && a.Checks == 1 {
				cases = append(cases, zsfCase5285{Label: x.Label + "-262144-1.zst", Size: a.Bytes, Plain: x.Bytes, SHA: x.SHA, Frames: int64(len(a.Rows)), Checks: true, Queries: x.Queries})
			}
		}
	}
	var mixed []struct {
		Label     string
		Bytes     int64
		RawBytes  int64  `json:"raw_bytes"`
		RawSHA    string `json:"raw_sha"`
		Desc      int
		Skippable int64
		Empty     int64 `json:"empty_normal"`
		Rows      []json.RawMessage
		Queries   []zsfQuery5285
	}
	read("studies/5284/out/reference.json", &mixed)
	for _, x := range mixed {
		cases = append(cases, zsfCase5285{Label: x.Label, Size: x.Bytes, Plain: x.RawBytes, SHA: x.RawSHA, Frames: int64(len(x.Rows)), Skip: x.Skippable, Empty: x.Empty, Checks: x.Desc&128 != 0, Queries: x.Queries})
	}
	var empty struct {
		Path         string
		Bytes, Count int64
		Desc         int
	}
	read("studies/5285/out/empty-fixture.json", &empty)
	dir := t.TempDir()
	s, e := OpenStore(dir)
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
	if _, e = w.SyncDir(os.Getenv("ZS_SEEKABLE5285"), "", FileTreeSyncOptions{Checksum: true, NoXattrs: true}); e != nil {
		t.Fatal(e)
	}
	root, e = w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	ctx := context.Background()
	n := 0
	var first *ZstdSeekableReader
	var firstCase zsfCase5285
	var firstExpected []byte
	for _, x := range cases {
		z, e := s.FileTreeOpenZstdSeekable(ctx, root.Tree, root.Gen, x.Label, ZstdSeekableOptions{})
		if e != nil {
			t.Fatal("open", x.Label, e)
		}
		info := z.Info()
		if info.FileBytes != x.Size || info.DecodedBytes != x.Plain || info.PlainSHA256 != x.SHA || info.Frames != x.Frames || info.SkippableFrames != x.Skip || info.EmptyFrames != x.Empty || info.Checksums != x.Checks || info.TreeGeneration != root.Gen || info.TreeCommitment != fmt.Sprintf("%x", root.commit) {
			t.Fatal("source receipt", x.Label, info)
		}
		h := sha256.New()
		if e = z.WriteRange(ctx, h, 0, z.Size()); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != x.SHA {
			t.Fatal("whole stream", x.Label, e)
		}
		for i, q := range x.Queries {
			b := make([]byte, q.Length)
			k, e := z.ReadAt(b, q.Offset)
			if e != nil || int64(k) != q.Length || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
				t.Fatal("actual selected", x.Label, q, e)
			}
			if i%8 == 0 {
				var out bytes.Buffer
				if e = z.WriteRange(ctx, &out, q.Offset, q.Length); e != nil || !bytes.Equal(out.Bytes(), b) {
					t.Fatal("stream selection", e)
				}
			}
			if first == nil {
				first = z
				firstCase = x
				firstExpected = append([]byte(nil), b...)
			}
			n++
		}
		tail := make([]byte, 8)
		if k, e := z.ReadAt(tail, z.Size()-3); k != 3 || e != io.EOF {
			t.Fatal("partial EOF", k, e)
		}
		if e = z.WriteRange(ctx, zsfShort5285{}, 0, 1); e != io.ErrShortWrite {
			t.Fatal("short writer", e)
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if e = z.WriteRange(canceled, io.Discard, 0, 1); e == nil {
			t.Fatal("canceled range")
		}
		if other, e := s.FileTreeOpenZstdSeekable(canceled, root.Tree, root.Gen, x.Label, ZstdSeekableOptions{}); e == nil || other != nil {
			t.Fatal("canceled open")
		}
		for _, o := range []ZstdSeekableOptions{{MaxVerifyBytes: info.FileBytes - 1}, {MaxIndexBytes: info.IndexCharge - 1}, {MaxFrameBytes: info.MaxCompressedFrame - 1}, {MaxDecodedFrameBytes: info.MaxDecodedFrame - 1}} {
			if other, e := s.FileTreeOpenZstdSeekable(ctx, root.Tree, root.Gen, x.Label, o); e == nil || other != nil {
				t.Fatal("one under", x.Label, o)
			}
		}
		other, e := s.FileTreeOpenZstdSeekable(ctx, root.Tree, root.Gen, x.Label, ZstdSeekableOptions{MaxVerifyBytes: info.FileBytes, MaxIndexBytes: info.IndexCharge, MaxFrameBytes: info.MaxCompressedFrame, MaxDecodedFrameBytes: info.MaxDecodedFrame})
		if e != nil || other.Info().PlainSHA256 != x.SHA {
			t.Fatal("exact bounds", e)
		}
		other.Close()
		if first != z {
			z.Close()
		}
		t.Logf("%s decoded=%d frames=%d skip=%d empty=%d actual queries=%d", x.Label, info.DecodedBytes, info.Frames, info.SkippableFrames, info.EmptyFrames, len(x.Queries))
	}
	if n != 384 || len(cases) != 7 {
		t.Fatal(n, len(cases))
	}
	z, e := s.FileTreeOpenZstdSeekable(ctx, root.Tree, root.Gen, empty.Path, ZstdSeekableOptions{})
	if e != nil || z.Size() != 0 || z.Info().FileBytes != empty.Bytes || z.Info().Frames != empty.Count {
		t.Fatal("actual empty", e)
	}
	if k, e := z.ReadAt(make([]byte, 1), 0); k != 0 || e != io.EOF {
		t.Fatal("empty EOF", k, e)
	}
	if e = z.WriteRange(ctx, io.Discard, 0, 0); e != nil {
		t.Fatal("empty stream", e)
	}
	z.Close()
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	if e != nil {
		t.Fatal(e)
	}
	if e = w.Remove(firstCase.Label); e != nil {
		t.Fatal(e)
	}
	head, e := w.Commit()
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	b := make([]byte, len(firstExpected))
	if _, e = first.ReadAt(b, firstCase.Queries[0].Offset); e != nil || !bytes.Equal(b, firstExpected) {
		t.Fatal("old pinned source", e)
	}
	if newer, e := s.FileTreeOpenZstdSeekable(ctx, head.Tree, head.Gen, firstCase.Label, ZstdSeekableOptions{}); e == nil || newer != nil {
		t.Fatal("new missing source")
	}
	if e = first.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = first.ReadAt(b, 0); e == nil {
		t.Fatal("closed view")
	}
	if e = first.Close(); e != nil {
		t.Fatal(e)
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	q := cases[3].Queries[0]
	cmd := exec.Command(os.Args[0], "-test.run", "^TestZstdSeekableCLIHelper5285$", "--", "zstd-seek-read", "--store", dir, "--gen", fmt.Sprint(root.Gen), "--offset", fmt.Sprint(q.Offset), "--length", fmt.Sprint(q.Length), root.Tree, cases[3].Label)
	cmd.Env = append(os.Environ(), "ZS_SEEKABLE5285_CLI=1")
	b, e = cmd.Output()
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != q.SHA {
		t.Fatal("CLI", e)
	}
}
func TestZstdSeekableCLIHelper5285(t *testing.T) {
	if os.Getenv("ZS_SEEKABLE5285_CLI") == "" {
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
