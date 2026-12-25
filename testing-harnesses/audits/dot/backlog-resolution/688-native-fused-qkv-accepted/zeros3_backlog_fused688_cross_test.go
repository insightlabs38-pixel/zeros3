package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

func TestBacklogFused688CrossRevision(t *testing.T) {
	base := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_688_BASE"))
	other := woven677Load(t, os.Getenv("ZEROS3_BACKLOG_688_INSTRUCT"))
	var q, k, v woven677Tensor
	for _, x := range other {
		switch {
		case strings.HasSuffix(x.name, ".q_proj.weight"):
			q = x
		case strings.HasSuffix(x.name, ".k_proj.weight"):
			k = x
		case strings.HasSuffix(x.name, ".v_proj.weight"):
			v = x
		}
	}
	if q.rows != 896 || k.rows != 128 || v.rows != 128 {
		t.Fatal("shape")
	}
	var target []byte
	for j := 0; j < 2; j++ {
		for _, x := range []woven677Tensor{q, k, v} {
			n := len(x.data) / 2
			target = append(target, x.data[j*n:(j+1)*n]...)
		}
	}
	for _, named := range []bool{false, true} {
		s, e := OpenStore(t.TempDir())
		if e != nil {
			t.Fatal(e)
		}
		defer s.Close()
		host := t.TempDir()
		woven677Write(t, host, base, 1)
		r, e := s.CheckpointSave(host, "", 0, nil, false, false)
		if e != nil {
			t.Fatal(e)
		}
		n := strings.TrimSuffix(q.name, "q_proj.weight") + "ordinary.weight"
		if named {
			n = strings.TrimSuffix(q.name, "q_proj.weight") + "qkv_proj.weight"
		}
		dest := t.TempDir()
		bodies := woven677Write(t, dest, []woven677Tensor{{n, q.dtype, 1152, 896, 2, target}}, 1)
		start := time.Now()
		got, e := s.CheckpointSave(dest, "", 0, []string{volKeyOf(r.Root.Tree, r.Root.Gen)}, false, false)
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("cross_revision named=%v referenced=%d compared=%d newblock=%d wall=%s", named, got.Stats.Referenced, got.Stats.Compared, got.Commit.BlockBytes, time.Since(start))
		x, e := s.FileTreeOpenReader(got.Root.Tree, got.Root.Gen)
		if e != nil {
			t.Fatal(e)
		}
		for n, w := range bodies {
			f, e := x.Open(n)
			if e != nil {
				t.Fatal(e)
			}
			b := make([]byte, len(w))
			nr, e := f.ReadAt(b, 0)
			if e != nil && e != io.EOF || nr != len(w) || !bytes.Equal(b, w) {
				t.Fatal("cross revision exact", e, nr)
			}
		}
		x.Close()
		if v, e := s.Verify(true); e != nil || !v.OK() {
			t.Fatal("deep", e, v.Issues)
		}
	}
}
