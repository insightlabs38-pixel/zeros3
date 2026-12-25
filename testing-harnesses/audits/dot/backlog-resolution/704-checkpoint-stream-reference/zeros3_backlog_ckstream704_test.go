package main

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type ck704Writer struct {
	f   *FileTreeFile
	off int64
}

func (w *ck704Writer) Write(p []byte) (int, error) {
	n, e := w.f.WriteAt(p, w.off)
	w.off += int64(n)
	if e == nil && n != len(p) {
		e = io.ErrShortWrite
	}
	return n, e
}
func ck704Scan(t *testing.T, ft *FileTree, tt []woven677Tensor, ranks int) {
	t.Helper()
	f := &ckFiles{size: map[string]int64{}, open: func(name string) (ckFileReader, error) { return ft.OpenFile(name, os.O_RDONLY, 0) }}
	if e := ft.Walk("", func(i FileTreeInfo) error {
		if i.Type == 0 {
			f.names = append(f.names, i.Path)
			f.size[i.Path] = i.Size
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	slices.Sort(f.names)
	if len(f.names) != ranks {
		t.Fatal("expected independent rank count", len(f.names), ranks)
	}
	l, e := ckScan(f)
	if e != nil || !l.status().Complete {
		t.Fatal("staged group completeness", e, l.status())
	}
	groups := ckGroups(l.parts)
	if len(groups) != 1 {
		t.Fatal("staged group count")
	}
	want := map[string]woven677Tensor{}
	for _, x := range tt {
		want[x.name] = x
	}
	for _, g := range groups {
		if len(g) != len(want) {
			t.Fatal("expected declared tensors")
		}
		for n, parts := range g {
			w, ok := want[n]
			if !ok || len(parts) != ranks {
				t.Fatal("expected rank boxes", n, len(parts))
			}
			p := ckPlacements(parts)
			if len(p) != 1 || !slices.Equal(p[0].whole, []int64{int64(w.rows), int64(w.cols)}) {
				t.Fatal("independent expected whole shape", n, p)
			}
		}
	}
}
func TestBacklogNativeCheckpointStream704(t *testing.T) {
	for _, dataset := range []string{"BASE", "INSTRUCT"} {
		tt := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_704_"+dataset))
		for _, ranks := range []int{1, 4, 8, 16} {
			for _, direct := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/r%d/direct=%v", dataset, ranks, direct), func(t *testing.T) {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					host := t.TempDir()
					var bodies map[string][]byte
					var r *FileTreeRoot
					var stats VolumeCommitStats
					var hostBytes, streamBytes int64
					at := time.Now()
					if !direct {
						bodies = woven677Write(t, host, tt, ranks)
						for _, b := range bodies {
							hostBytes += int64(len(b))
						}
						got, e := s.CheckpointSave(host, "", 0, nil, false, false)
						if e != nil {
							t.Fatal(e)
						}
						r, stats = got.Root, got.Commit
					} else {
						ft, e := s.fileTreeNew()
						if e != nil {
							t.Fatal(e)
						}
						defer ft.Close()
						for rank := 0; rank < ranks; rank++ {
							header, _ := dcp689header(t, tt, rank, ranks)
							f, e := ft.OpenFile(fmt.Sprintf("rank-%02d.safetensors", rank), os.O_CREATE|os.O_RDWR, 0600)
							if e != nil {
								t.Fatal(e)
							}
							w := &ck704Writer{f: f}
							bw := bufio.NewWriterSize(w, 64<<10)
							if n, e := bw.Write(header); e != nil || n != len(header) {
								t.Fatal(n, e)
							}
							for _, x := range tt {
								c0, c1 := x.cols*rank/ranks, x.cols*(rank+1)/ranks
								for row := 0; row < x.rows; row++ {
									b := x.data[(row*x.cols+c0)*x.elem : (row*x.cols+c1)*x.elem]
									if n, e := bw.Write(b); e != nil || n != len(b) {
										t.Fatal(n, e)
									}
								}
							}
							if e = bw.Flush(); e != nil {
								t.Fatal(e)
							}
							streamBytes += w.off
							if e = f.Close(); e != nil {
								t.Fatal(e)
							}
						}
						ck704Scan(t, ft, tt, ranks)
						r, e = ft.Commit()
						if e != nil {
							t.Fatal(e)
						}
						stats = ft.LastCommit()
					}
					elapsed := time.Since(at)
					if direct {
						if entries, e := os.ReadDir(host); e != nil || len(entries) != 0 {
							t.Fatal("stream wrote host file", e)
						}
						bodies = woven677Write(t, filepath.Join(t.TempDir(), "oracle"), tt, ranks)
					}
					rd, e := s.FileTreeOpenReader(r.Tree, r.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer rd.Close()
					for n, w := range bodies {
						f, e := rd.Open(n)
						if e != nil {
							t.Fatal(e)
						}
						b := make([]byte, len(w))
						nr, e := f.ReadAt(b, 0)
						if e != nil && e != io.EOF || nr != len(w) || !bytes.Equal(b, w) {
							t.Fatal("exact full streamed rank", n, nr, e)
						}
					}
					c, e := s.CheckpointOpen(r.Tree, r.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer c.Close()
					if !c.Status().Complete {
						t.Fatal(c.Status())
					}
					by := map[string]woven677Tensor{}
					for _, x := range tt {
						by[x.name] = x
					}
					for _, x := range c.Tensors() {
						var got bytes.Buffer
						if e = c.Write(&got, &x, nil, nil); e != nil || !bytes.Equal(got.Bytes(), by[x.Name].data) {
							t.Fatal("logical tensor", x.Name, e)
						}
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal("deep", e, v.Issues)
					}
					t.Logf("ckstream704 dataset=%s ranks=%d direct=%v host_bytes=%d stream_bytes=%d new_blocks=%d new_nodes=%d elapsed=%s", dataset, ranks, direct, hostBytes, streamBytes, stats.BlockBytes, stats.NodeBytes, elapsed)
				})
			}
		}
	}
}
