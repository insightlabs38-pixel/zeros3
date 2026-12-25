package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func cap1131Refs(s *Store) (map[archiveRoot]int, int, error) {
	out := map[archiveRoot]int{}
	n := 0
	ids, e := s.rootIDs(fileTreeKind)
	if e != nil {
		return nil, 0, e
	}
	for _, id := range ids {
		gs, e := s.FileTreeGenerations(id)
		if e != nil {
			return nil, 0, e
		}
		for _, g := range gs {
			r, e := s.CaptureAt(id, g, true)
			if errors.Is(e, errVolumeArgument) || errors.Is(e, errNoSuchFileTree) {
				continue
			}
			if e != nil {
				return nil, 0, e
			}
			if len(r.Missing) > 0 {
				return nil, 0, fmt.Errorf("capture missing before retention")
			}
			n++
			for _, m := range r.Members {
				out[m.root()]++
			}
		}
	}
	return out, n, nil
}
func cap1131Take(t *testing.T, s *Store, series string, ms []CaptureMember) *CaptureResult {
	t.Helper()
	r := CaptureRequest{Version: 1, Series: series, Operation: newUUIDv7(), Members: ms}
	if series == "" {
		r.Series = newUUIDv7()
		r.New = true
		r.Name = "local-retention-reference"
	}
	out, e := s.CaptureTake(r, nil)
	if e != nil {
		t.Fatal(e)
	}
	return out
}
func TestBacklogCaptureRetention1131(t *testing.T) {
	for _, protect := range []bool{false, true} {
		t.Run(fmt.Sprintf("protect=%t", protect), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			v, e := s.VolumeCreate(1<<20, VolumeGeometry{4096, 16})
			if e != nil {
				t.Fatal(e)
			}
			tree, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			initial, e := tree.OpenFile("file", os.O_CREATE|os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = initial.WriteAt(make([]byte, 4096), 0); e != nil {
				t.Fatal(e)
			}
			initial.Close()
			head, e := tree.Commit()
			if e != nil {
				t.Fatal(e)
			}
			id := head.Tree
			tree.Close()
			// Unrelated ordinary trees and multiple application-owned generations.
			for i := 0; i < 8; i++ {
				w, e := s.fileTreeNew()
				if e != nil {
					t.Fatal(e)
				}
				h, e := w.OpenFile("other", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if _, e = h.WriteAt([]byte{byte(i)}, 0); e != nil {
					t.Fatal(e)
				}
				h.Close()
				if _, e = w.Commit(); e != nil {
					t.Fatal(e)
				}
				w.Close()
			}
			members := []CaptureMember{{Name: "disk", Kind: "volume", ID: v.Volume}, {Name: "files", Kind: "tree", ID: id}}
			var seriesA, seriesB string
			var records []*CaptureResult
			want := map[archiveRoot]int{}
			for i := 1; i <= 12; i++ {
				p := bytes.Repeat([]byte{byte(i)}, 4096)
				w, e := s.VolumeOpenWriter(v.Volume, 0)
				if e != nil {
					t.Fatal(e)
				}
				if n, e := w.WriteAt(p, 0); n != len(p) || e != nil {
					t.Fatal(e)
				}
				if _, e = w.Commit(); e != nil {
					t.Fatal(e)
				}
				w.Close()
				tw, e := s.FileTreeOpen(id, 0)
				if e != nil {
					t.Fatal(e)
				}
				f, e := tw.OpenFile("file", os.O_CREATE|os.O_RDWR, 0600)
				if e != nil {
					t.Fatal(e)
				}
				if n, e := f.WriteAt(p, 0); e != nil || n != len(p) {
					t.Fatal(e)
				}
				f.Close()
				if _, e = tw.Commit(); e != nil {
					t.Fatal(e)
				}
				tw.Close()
				if i%3 == 0 && i < 12 {
					a := cap1131Take(t, s, seriesA, members)
					seriesA = a.Series
					records = append(records, a)
					for _, m := range a.Members {
						want[m.root()]++
					}
					if i == 6 || i == 9 {
						b := cap1131Take(t, s, seriesB, members)
						seriesB = b.Series
						records = append(records, b)
						for _, m := range b.Members {
							want[m.root()]++
						}
					}
				}
			}
			for _, r := range records {
				v, e := s.CaptureVerify(r.Series, r.Generation)
				if e != nil || len(v.Missing) != 0 {
					t.Fatal("initial complete capture", e)
				}
			}
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			at := time.Now()
			refs, count, e := cap1131Refs(s)
			elapsed := time.Since(at)
			runtime.ReadMemStats(&b)
			if e != nil || count != len(records) || len(refs) != len(want) {
				t.Fatal("exact reference plan", count, len(refs), e)
			}
			for k, n := range want {
				if refs[k] != n {
					t.Fatal("multiplicity", k, n, refs[k])
				}
			}
			vs, e := s.VolumeGenerations(v.Volume)
			if e != nil {
				t.Fatal(e)
			}
			ts, e := s.FileTreeGenerations(id)
			if e != nil {
				t.Fatal(e)
			}
			var readers []io.Closer
			if protect {
				for k := range refs {
					switch k.Kind {
					case "volume":
						r, e := s.VolumeOpenReader(k.ID, k.Generation)
						if e != nil {
							t.Fatal(e)
						}
						readers = append(readers, r)
					case "tree":
						r, e := s.FileTreeOpenReader(k.ID, k.Generation)
						if e != nil {
							t.Fatal(e)
						}
						readers = append(readers, r)
					}
				}
			}
			n1, e := s.VolumeRetain(v.Volume, 1)
			if e != nil {
				t.Fatal(e)
			}
			n2, e := s.FileTreeRetain(id, 1)
			if e != nil {
				t.Fatal(e)
			}
			va, e := s.VolumeGenerations(v.Volume)
			if e != nil {
				t.Fatal(e)
			}
			ta, e := s.FileTreeGenerations(id)
			if e != nil {
				t.Fatal(e)
			}
			expected := func(kind, a string, prior []uint64) []uint64 {
				out := []uint64{}
				for _, g := range prior {
					if g == prior[len(prior)-1] || protect && want[archiveRoot{Kind: kind, ID: a, Generation: g}] > 0 {
						out = append(out, g)
					}
				}
				return out
			}
			if !slices.Equal(va, expected("volume", v.Volume, vs)) || !slices.Equal(ta, expected("tree", id, ts)) {
				t.Fatal("retention behavior", va, ta)
			}
			complete := 0
			for _, r := range records {
				a, e := s.CaptureAt(r.Series, r.Generation, true)
				if e != nil {
					t.Fatal(e)
				}
				if len(a.Missing) == 0 {
					complete++
					if protect {
						if _, e = s.CaptureVerify(r.Series, r.Generation); e != nil {
							t.Fatal("protected full verify", e)
						}
					}
				}
			}
			if protect && complete != len(records) || !protect && complete != 0 {
				t.Fatal("reference semantics", complete)
			}
			// Verify the latest native application-owned roots independently.
			vr, e := s.VolumeOpenReader(v.Volume, 0)
			if e != nil {
				t.Fatal(e)
			}
			d := make([]byte, 4096)
			if n, e := vr.ReadAt(d, 0); n != len(d) || e != nil {
				t.Fatal(e)
			}
			vr.Close()
			if sha256.Sum256(d) != sha256.Sum256(bytes.Repeat([]byte{12}, 4096)) {
				t.Fatal("volume head")
			}
			tr, e := s.FileTreeOpenReader(id, 0)
			if e != nil {
				t.Fatal(e)
			}
			file, e := tr.Open("file")
			if e != nil {
				t.Fatal(e)
			}
			if n, e := file.ReadAt(d, 0); n != len(d) || e != nil {
				t.Fatal(e)
			}
			tr.Close()
			if sha256.Sum256(d) != sha256.Sum256(bytes.Repeat([]byte{12}, 4096)) {
				t.Fatal("tree head")
			}
			for _, r := range readers {
				if e = r.Close(); e != nil {
					t.Fatal(e)
				}
			}
			if protect {
				a, e := s.VolumeRetain(v.Volume, 1)
				if e != nil {
					t.Fatal(e)
				}
				b, e := s.FileTreeRetain(id, 1)
				if e != nil {
					t.Fatal(e)
				}
				if a != len(va)-1 || b != len(ta)-1 {
					t.Fatal("ephemeral protection release", a, b)
				}
			}
			vres, e := s.Verify(true)
			if e != nil || !vres.OK() {
				t.Fatal("native deep", vres, e)
			}
			t.Logf("captureretention1131 protect=%t captures=%d unique_refs=%d volume_before=%d tree_before=%d volume_removed=%d tree_removed=%d complete_captures=%d scan_wall_ns=%d scan_alloc=%d", protect, count, len(refs), len(vs), len(ts), n1, n2, complete, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
		})
	}
}
