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

type nativeWriterFrame5300 struct {
	Compressed, Decoded int
	SHA                 string
}
type nativeWriterRef5300 struct {
	Label, Mode, Path, PlainSHA, EncodedSHA      string
	PlainBytes, EncodedBytes, TableBytes         int64
	Frames                                       []nativeWriterFrame5300
	ElapsedNS, ReusedBytes, NewDistinctPlusTable int64
}
type slowReader5300 struct{ r *bytes.Reader }

func (r slowReader5300) Read(b []byte) (int, error) { return r.r.Read(b[:min(7, len(b))]) }

type shortWriter5300 struct{}

func (shortWriter5300) Write(b []byte) (int, error) { return 0, nil }

type idleReader5300 struct{}

func (idleReader5300) Read(b []byte) (int, error) { return 0, nil }
func require5300(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func TestSeekableWriterNative5300(t *testing.T) {
	base := os.Getenv("ZS_ROOT5300")
	source := os.Getenv("ZS_SOURCE5288")
	out := os.Getenv("ZS_OUTPUT5288")
	b, e := os.ReadFile(filepath.Join(base, "studies/5288/out/external.json"))
	require5300(t, e)
	var refs []nativeWriterRef5300
	require5300(t, json.Unmarshal(b, &refs))
	db := t.TempDir()
	s, e := OpenStore(db)
	require5300(t, e)
	root, e := s.FileTreeCreate()
	require5300(t, e)
	w, e := s.FileTreeOpen(root.Tree, root.Gen)
	require5300(t, e)
	_, e = w.SyncDir(source, "", FileTreeSyncOptions{Checksum: true, NoXattrs: true})
	require5300(t, e)
	root, e = w.Commit()
	require5300(t, e)
	w.Close()
	ctx := context.Background()
	for i := range refs {
		x := &refs[i]
		name := x.Label + ".raw"
		dest := filepath.Join(out, x.Label+"-"+x.Mode+".zst")
		f, e := os.Create(dest)
		require5300(t, e)
		info, e := s.FileTreeWriteZstdSeekable(ctx, root.Tree, root.Gen, name, f, ZstdSeekableWriteOptions{Fixed: x.Mode == "fixed"})
		require5300(t, e)
		require5300(t, f.Close())
		q := info.Stream
		if info.Tree != root.Tree || info.TreeGeneration != root.Gen || info.TreeCommitment != fmt.Sprintf("%x", root.commit) || info.Path != name || q.PlainBytes != x.PlainBytes || q.EncodedBytes != x.EncodedBytes || q.Frames != int64(len(x.Frames)) || q.TableBytes != x.TableBytes || q.PlainSHA256 != x.PlainSHA || q.EncodedSHA256 != x.EncodedSHA {
			t.Fatal("exact output receipt", x.Label, x.Mode, q)
		}
		b, e := os.ReadFile(dest)
		require5300(t, e)
		if fmt.Sprintf("%x", sha256.Sum256(b)) != x.EncodedSHA {
			t.Fatal("output SHA")
		}
		x.Path = dest
		x.ElapsedNS = 0
		t.Logf("%s %s exact bytes=%d frames=%d", x.Label, x.Mode, q.EncodedBytes, q.Frames)
	}
	if len(refs) != 12 {
		t.Fatal("source count")
	}
	b, e = json.MarshalIndent(refs, "", "  ")
	require5300(t, e)
	require5300(t, os.WriteFile(filepath.Join(out, "native.json"), append(b, '\n'), 0600))
	// Native old-generation pin must still export the same standard source after
	// a later generation removes the file.
	x := refs[0]
	w, e = s.FileTreeOpen(root.Tree, root.Gen)
	require5300(t, e)
	require5300(t, w.Remove(x.Label+".raw"))
	head, e := w.Commit()
	require5300(t, e)
	w.Close()
	if _, e = s.FileTreeWriteZstdSeekable(ctx, head.Tree, head.Gen, x.Label+".raw", io.Discard, ZstdSeekableWriteOptions{}); e == nil {
		t.Fatal("new missing")
	}
	q, e := s.FileTreeWriteZstdSeekable(ctx, root.Tree, root.Gen, x.Label+".raw", io.Discard, ZstdSeekableWriteOptions{Fixed: x.Mode == "fixed"})
	require5300(t, e)
	if q.Stream.EncodedSHA256 != x.EncodedSHA {
		t.Fatal("old pin")
	}
	require5300(t, s.Close())
	args := []string{"-test.run", "^TestSeekableWriterCLIHelper5300$", "--", "zstd-seek-write", "--store", db, "--gen", fmt.Sprint(root.Gen)}
	if x.Mode == "fixed" {
		args = append(args, "--fixed")
	}
	args = append(args, root.Tree, x.Label+".raw")
	cmd := exec.Command(os.Args[0], args...)
	cmd.Env = append(os.Environ(), "ZS_SEEK_WRITER5300_CLI=1")
	b, e = cmd.Output()
	require5300(t, e)
	if fmt.Sprintf("%x", sha256.Sum256(b)) != x.EncodedSHA {
		t.Fatal("CLI old source")
	}
}
func TestSeekableWriterControls5300(t *testing.T) {
	ctx := context.Background()
	sample := []byte("actual short stream\x00binary exact")
	var a, b bytes.Buffer
	x, e := WriteZstdSeekable(ctx, bytes.NewReader(sample), &a, ZstdSeekableWriteOptions{})
	require5300(t, e)
	y, e := WriteZstdSeekable(ctx, slowReader5300{bytes.NewReader(sample)}, &b, ZstdSeekableWriteOptions{})
	require5300(t, e)
	if x != y || !bytes.Equal(a.Bytes(), b.Bytes()) {
		t.Fatal("reader fragmentation")
	}
	a.Reset()
	empty, e := WriteZstdSeekable(ctx, bytes.NewReader(nil), &a, ZstdSeekableWriteOptions{MaxTableBytes: 17})
	require5300(t, e)
	if empty.EncodedBytes != 17 || empty.PlainBytes != 0 || empty.Frames != 0 || empty.TableBytes != 17 {
		t.Fatal("empty")
	}
	a.Reset()
	if _, e = WriteZstdSeekable(ctx, bytes.NewReader(sample), &a, ZstdSeekableWriteOptions{MaxTableBytes: 28}); e == nil || a.Len() != 0 {
		t.Fatal("one-under table")
	}
	a.Reset()
	if _, e = WriteZstdSeekable(ctx, bytes.NewReader(sample), &a, ZstdSeekableWriteOptions{MaxTableBytes: 29}); e != nil {
		t.Fatal("exact table", e)
	}
	if _, e = WriteZstdSeekable(ctx, bytes.NewReader(sample), shortWriter5300{}, ZstdSeekableWriteOptions{}); e != io.ErrShortWrite {
		t.Fatal("short writer", e)
	}
	if _, e = WriteZstdSeekable(ctx, idleReader5300{}, io.Discard, ZstdSeekableWriteOptions{}); e != io.ErrNoProgress {
		t.Fatal("nonprogress", e)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, e = WriteZstdSeekable(canceled, bytes.NewReader(sample), io.Discard, ZstdSeekableWriteOptions{}); e == nil {
		t.Fatal("cancellation")
	}
}
func TestSeekableWriterCLIHelper5300(t *testing.T) {
	if os.Getenv("ZS_SEEK_WRITER5300_CLI") == "" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runTree(os.Args[i+1:])
			os.Exit(0)
		}
	}
	t.Fatal("missing CLI")
}
