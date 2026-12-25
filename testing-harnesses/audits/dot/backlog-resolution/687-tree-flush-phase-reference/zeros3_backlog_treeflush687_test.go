package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type tree687Phase struct{ store, meta, root, data, parallel, publish, total time.Duration }
type tree687Capture struct {
	on     bool
	values []tree687Phase
}

var backlogTree687 tree687Capture

func (c *tree687Capture) record(a, b, d, e, f, g, h time.Duration) {
	if c.on {
		c.values = append(c.values, tree687Phase{a, b, d, e, f, g, h})
	}
}
func tree687Pct(v []time.Duration, p int) time.Duration {
	v = slices.Clone(v)
	slices.Sort(v)
	return v[(len(v)-1)*p/100]
}
func TestBacklogNativeTreeFlushCost687(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_687_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(raw) < 1<<20 {
		t.Fatal(e)
	}
	for _, mode := range []string{"tmpfs", "ext4"} {
		t.Run(mode, func(t *testing.T) {
			var dir string
			if mode == "tmpfs" {
				dir = t.TempDir()
			} else {
				dir, e = os.MkdirTemp(root, "treeflush687-owned-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(dir)
			}
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			tree, e := s.fileTreeNew()
			if e != nil {
				t.Fatal(e)
			}
			defer tree.Close()
			h, e := tree.OpenFile("body", os.O_CREATE|os.O_RDWR, 0600)
			if e != nil {
				t.Fatal(e)
			}
			want := bytes.Clone(raw[:1<<20])
			if _, e = h.WriteAt(want, 0); e != nil {
				t.Fatal(e)
			}
			if _, e = tree.Commit(); e != nil {
				t.Fatal(e)
			}
			lastName := "body"
			for _, profile := range []string{"write-each", "write-batch8", "metadata-rename"} {
				backlogTree687.values = nil
				backlogTree687.on = true
				var walls []time.Duration
				var blocks, nodes, roots int64
				n := 64
				batch := 1
				if profile == "write-batch8" {
					n = 16
					batch = 8
				}
				if profile == "metadata-rename" {
					n = 32
					if e = h.Close(); e != nil {
						t.Fatal(e)
					}
				}
				for i := 0; i < n; i++ {
					at := time.Now()
					if profile == "metadata-rename" {
						next := "renamed"
						if lastName == "renamed" {
							next = "body"
						}
						if e = tree.Rename(lastName, next); e != nil {
							t.Fatal(e)
						}
						lastName = next
					} else {
						for j := 0; j < batch; j++ {
							pos := ((i*batch + j) * 6719) % (len(want) - 4096)
							from := ((i*batch + j + 1000) * 2903) % (len(raw) - 4096)
							p := raw[from : from+4096]
							copy(want[pos:pos+4096], p)
							if _, e = h.WriteAt(p, int64(pos)); e != nil {
								t.Fatal(e)
							}
						}
					}
					if _, e = tree.Commit(); e != nil {
						t.Fatal(e)
					}
					walls = append(walls, time.Since(at))
					st := tree.LastCommit()
					blocks += st.BlockBytes
					nodes += st.NodeBytes
					roots += st.RootBytes
				}
				backlogTree687.on = false
				if len(backlogTree687.values) != n {
					t.Fatal("actual durable tree commits", len(backlogTree687.values), n)
				}
				var store, meta, stage, data, parallel, publish, total []time.Duration
				for _, p := range backlogTree687.values {
					store = append(store, p.store)
					meta = append(meta, p.meta)
					stage = append(stage, p.root)
					data = append(data, p.data)
					parallel = append(parallel, p.parallel)
					publish = append(publish, p.publish)
					total = append(total, p.total)
				}
				t.Logf("tree_commit_cost medium=%s profile=%s commits=%d writes_per_commit=%d wall_p50=%s wall_p95=%s store_p50=%s meta_p50=%s stage_root_p50=%s data_flush_p50=%s parallel_stage_p50=%s publish_p50=%s commit_p50=%s new_blocks=%d new_nodes=%d roots=%d", mode, profile, n, batch, tree687Pct(walls, 50), tree687Pct(walls, 95), tree687Pct(store, 50), tree687Pct(meta, 50), tree687Pct(stage, 50), tree687Pct(data, 50), tree687Pct(parallel, 50), tree687Pct(publish, 50), tree687Pct(total, 50), blocks, nodes, roots)
				r, e := s.FileTreeOpenReader(tree.Head().Tree, tree.Head().Gen)
				if e != nil {
					t.Fatal(e)
				}
				f, e := r.Open(lastName)
				if e != nil {
					t.Fatal(e)
				}
				got := make([]byte, len(want))
				if n, e := f.ReadAt(got, 0); e != nil || n != len(got) || !bytes.Equal(got, want) {
					t.Fatal("exact native profile commit", profile, n, e)
				}
				r.Close()
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal("native tree deep", e, v.Issues)
			}
		})
	}
}
