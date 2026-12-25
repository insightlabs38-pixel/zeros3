package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBacklogFused688(t *testing.T) {
	for _, family := range []string{"BASE", "INSTRUCT"} {
		t.Run(family, func(t *testing.T) {
			ss := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_688_"+family))
			var q, k, v woven677Tensor
			for _, x := range ss {
				switch {
				case strings.HasSuffix(x.name, ".q_proj.weight"):
					q = x
				case strings.HasSuffix(x.name, ".k_proj.weight"):
					k = x
				case strings.HasSuffix(x.name, ".v_proj.weight"):
					v = x
				}
			}
			if q.rows != 896 || k.rows != 128 || v.rows != 128 || q.cols != 896 || k.cols != q.cols || v.cols != q.cols {
				t.Fatal("actual shape")
			}
			name := strings.TrimSuffix(q.name, "q_proj.weight") + "qkv_proj.weight"
			concat := append(append(append([]byte{}, q.data...), k.data...), v.data...)
			var inter []byte
			for j := 0; j < 2; j++ {
				for _, x := range []woven677Tensor{q, k, v} {
					n := len(x.data) / 2
					inter = append(inter, x.data[j*n:(j+1)*n]...)
				}
			}
			altered := bytes.Clone(inter)
			for j := 4096; j < 8192; j++ {
				altered[j] ^= 1
			}
			for _, c := range []struct {
				n        string
				src, dst int
				data     []byte
				exact    bool
				named    bool
			}{
				{"concat", 1, 1, concat, true, true}, {"heads", 1, 1, inter, true, true}, {"column-target", 1, 4, inter, true, true}, {"column-source", 2, 1, inter, true, true}, {"both-column", 2, 4, inter, true, true}, {"changed", 1, 1, altered, false, true}, {"ordinary-control", 1, 1, inter, false, false},
			} {
				t.Run(c.n, func(t *testing.T) {
					s, e := OpenStore(t.TempDir())
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					host := t.TempDir()
					woven677Write(t, host, ss, c.src)
					base, e := s.CheckpointSave(host, "", 0, nil, false, false)
					if e != nil {
						t.Fatal(e)
					}
					dest := t.TempDir()
					target := name
					if !c.named {
						target = strings.TrimSuffix(q.name, "q_proj.weight") + "ordinary.weight"
					}
					bodies := woven677Write(t, dest, []woven677Tensor{{target, q.dtype, 1152, 896, 2, c.data}}, c.dst)
					start := time.Now()
					got, e := s.CheckpointSave(dest, "", 0, []string{volKeyOf(base.Root.Tree, base.Root.Gen)}, false, false)
					if e != nil {
						t.Fatal(e)
					}
					t.Logf("fused688 family=%s case=%s logical=%d referenced=%d woven=%d compared=%d new_block=%d new_node=%d save=%s", family, c.n, len(c.data), got.Stats.Referenced, got.Stats.Woven, got.Stats.Compared, got.Commit.BlockBytes, got.Commit.NodeBytes, time.Since(start))
					r, e := s.FileTreeOpenReader(got.Root.Tree, got.Root.Gen)
					if e != nil {
						t.Fatal(e)
					}
					defer r.Close()
					for n, w := range bodies {
						f, e := r.Open(n)
						if e != nil {
							t.Fatal(e)
						}
						b := make([]byte, len(w))
						nread, e := f.ReadAt(b, 0)
						if e != nil && e != io.EOF || nread != len(w) || !bytes.Equal(b, w) {
							t.Fatal("exact checkpoint bytes", n, nread, e)
						}
					}
					if v, e := s.Verify(true); e != nil || !v.OK() {
						t.Fatal("deep", e, v.Issues)
					}
					if c.exact && got.Stats.Referenced != int64(len(c.data)) {
						t.Errorf("incomplete exact mapping: %d", got.Stats.Referenced)
					}
					if c.n == "changed" && got.Stats.Referenced >= int64(len(c.data)) {
						t.Error("changed bytes fully mapped")
					}
					if !c.named && got.Stats.Referenced != 0 {
						t.Error("ordinary name unexpectedly mapped")
					}
				})
			}
		})
	}
}
