package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

type zComposePiece5289 struct {
	Kind           string
	Offset, Length int64
	TargetOffset   int64 `json:"target_offset"`
}
type zComposePlan5289 struct {
	Label            string
	OldFile          string `json:"old_file"`
	NewFile          string `json:"new_file"`
	OldSHA           string `json:"old_sha"`
	TargetSHA        string `json:"target_sha"`
	OldBytes         int64  `json:"old_bytes"`
	TargetBytes      int64  `json:"target_bytes"`
	ReusedBytes      int64  `json:"reused_bytes"`
	LiteralBytes     int64  `json:"literal_bytes"`
	Unmerged, Merged []zComposePiece5289
}
type zFoot5289 struct{ Logical, Allocated, Files int64 }

func zDisk5289(root string) (map[string]zFoot5289, error) {
	out := map[string]zFoot5289{}
	e := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if !d.Type().IsRegular() {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		r, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		top := strings.Split(r, string(os.PathSeparator))[0]
		v := out[top]
		v.Files++
		v.Logical += i.Size()
		if st, ok := i.Sys().(*syscall.Stat_t); ok {
			v.Allocated += st.Blocks * 512
		}
		out[top] = v
		return nil
	})
	return out, e
}
func zDelta5289(a, b map[string]zFoot5289) map[string]zFoot5289 {
	out := map[string]zFoot5289{}
	for k, x := range b {
		v := a[k]
		out[k] = zFoot5289{x.Logical - v.Logical, x.Allocated - v.Allocated, x.Files - v.Files}
	}
	for k, v := range a {
		if _, ok := b[k]; !ok {
			out[k] = zFoot5289{-v.Logical, -v.Allocated, -v.Files}
		}
	}
	return out
}
func zAll5289(a map[string]zFoot5289) zFoot5289 {
	var out zFoot5289
	for _, v := range a {
		out.Logical += v.Logical
		out.Allocated += v.Allocated
		out.Files += v.Files
	}
	return out
}

type zComposeReport5289 struct {
	Label, Mode, TargetSHA, OldSHA string
	Named, Copied, Literal         int64
	ElapsedNS                      int64
	Pieces                         int
	Delta                          zFoot5289
	ByTop                          map[string]zFoot5289
}

func TestZstdSeekableComposeActual5289(t *testing.T) {
	base := os.Getenv("ZS_ROOT5289")
	source := os.Getenv("ZS_ENCODED5289")
	output := os.Getenv("ZS_OUTPUT5289")
	raw, e := os.ReadFile(filepath.Join(base, "studies/5289/out/plan.json"))
	if e != nil {
		t.Fatal(e)
	}
	var plans []zComposePlan5289
	if e = json.Unmarshal(raw, &plans); e != nil {
		t.Fatal(e)
	}
	var reports []zComposeReport5289
	for _, x := range plans {
		old, e := os.ReadFile(filepath.Join(source, x.OldFile))
		if e != nil {
			t.Fatal(e)
		}
		target, e := os.ReadFile(filepath.Join(source, x.NewFile))
		if e != nil {
			t.Fatal(e)
		}
		if fmt.Sprintf("%x", sha256.Sum256(old)) != x.OldSHA || fmt.Sprintf("%x", sha256.Sum256(target)) != x.TargetSHA || int64(len(old)) != x.OldBytes || int64(len(target)) != x.TargetBytes {
			t.Fatal("source pins")
		}
		for _, mode := range []string{"ordinary", "unmerged", "merged"} {
			dir, e := os.MkdirTemp(base, "native-compose5289-")
			if e != nil {
				t.Fatal(e)
			}
			func() {
				defer os.RemoveAll(dir)
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				root, e := s.FileTreeCreate()
				if e != nil {
					t.Fatal(e)
				}
				w, e := s.FileTreeOpen(root.Tree, root.Gen)
				if e != nil {
					t.Fatal(e)
				}
				if e = w.Apply(&FileTreeOp{Op: "put", Path: "old.zst", Data: old}); e != nil {
					t.Fatal(e)
				}
				root, e = w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				w.Close()
				before, e := zDisk5289(dir)
				if e != nil {
					t.Fatal(e)
				}
				w, e = s.FileTreeOpen(root.Tree, root.Gen)
				if e != nil {
					t.Fatal(e)
				}
				var named, copied, literal int64
				var pieces int
				start := time.Now()
				if mode == "ordinary" {
					e = w.Apply(&FileTreeOp{Op: "put", Path: "target.zst", Data: target})
					literal = int64(len(target))
					pieces = 1
				} else {
					plan := x.Unmerged
					if mode == "merged" {
						plan = x.Merged
					}
					pieces = len(plan)
					src := ComposeSource{Tree: root.Tree, Generation: root.Gen, Commitment: fmt.Sprintf("%x", root.commit), Path: "old.zst"}
					ranges := make([]RootRange, 0, len(plan))
					var at int64
					for _, p := range plan {
						if p.TargetOffset != at || p.Length <= 0 || p.TargetOffset+p.Length > int64(len(target)) {
							t.Fatal("compose plan geometry")
						}
						at += p.Length
						if p.Kind == "source" {
							n := p.Length
							ranges = append(ranges, RootRange{From: &src, Offset: p.Offset, Length: &n})
						} else if p.Kind == "literal" {
							literal += p.Length
							ranges = append(ranges, RootRange{Data: target[p.Offset : p.Offset+p.Length]})
						} else {
							t.Fatal("plan kind")
						}
					}
					if at != int64(len(target)) {
						t.Fatal("complete plan")
					}
					e = w.Apply(&FileTreeOp{Op: "compose", Path: "target.zst", Ranges: ranges, SHA256: x.TargetSHA})
					if w.from != nil {
						named = w.from.named
						copied = w.from.copied
					}
				}
				if e != nil {
					t.Fatal("apply", x.Label, mode, e)
				}
				head, e := w.Commit()
				if e != nil {
					t.Fatal(e)
				}
				w.Close()
				elapsed := time.Since(start)
				after, e := zDisk5289(dir)
				if e != nil {
					t.Fatal(e)
				}
				delta := zDelta5289(before, after)
				r, e := s.FileTreeOpenReader(head.Tree, head.Gen)
				if e != nil {
					t.Fatal(e)
				}
				f, e := r.Open("target.zst")
				if e != nil || f.Info.Size != int64(len(target)) {
					t.Fatal("target stat", e)
				}
				b := make([]byte, len(target))
				if k, e := f.ReadAt(b, 0); e != nil || k != len(b) || !bytes.Equal(b, target) {
					t.Fatal("native target exact", e, k)
				}
				r.Close()
				oldr, e := s.FileTreeOpenReader(root.Tree, root.Gen)
				if e != nil {
					t.Fatal(e)
				}
				of, e := oldr.Open("old.zst")
				if e != nil {
					t.Fatal(e)
				}
				h := sha256.New()
				if _, e = io.Copy(h, io.NewSectionReader(of, 0, of.Info.Size)); e != nil || fmt.Sprintf("%x", h.Sum(nil)) != x.OldSHA {
					t.Fatal("source old root exact", e)
				}
				oldr.Close()
				if e = os.WriteFile(filepath.Join(output, x.Label+"-"+mode+".zst"), b, 0600); e != nil {
					t.Fatal(e)
				}
				rep := zComposeReport5289{x.Label, mode, x.TargetSHA, x.OldSHA, named, copied, literal, int64(elapsed), pieces, zAll5289(delta), delta}
				reports = append(reports, rep)
				t.Logf("%s %s named=%d copied=%d literal=%d pieces=%d delta=%+v", x.Label, mode, named, copied, literal, pieces, rep.Delta)
			}()
		}
	}
	if len(reports) != 9 {
		t.Fatal(len(reports))
	}
	b, e := json.MarshalIndent(reports, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(output, "native.json"), append(b, '\n'), 0600); e != nil {
		t.Fatal(e)
	}
}
