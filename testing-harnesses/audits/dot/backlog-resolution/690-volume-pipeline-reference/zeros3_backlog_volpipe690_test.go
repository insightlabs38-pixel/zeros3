package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"
)

var backlogVol690 struct {
	sync.Mutex
	active bool
	counts map[string][]time.Duration
}

func backlogVol690Measure(label string, start time.Time) {
	d := time.Since(start)
	backlogVol690.Lock()
	defer backlogVol690.Unlock()
	if backlogVol690.active {
		backlogVol690.counts[label] = append(backlogVol690.counts[label], d)
	}
}
func vol690Profile(t *testing.T, root, medium, source string, block int, flush bool) {
	raw, e := os.ReadFile(source)
	if e != nil || len(raw) < 1<<20 {
		t.Fatal("actual corpus", e)
	}
	var dir string
	if medium == "tmpfs" {
		dir = t.TempDir()
	} else {
		dir, e = os.MkdirTemp(root, "volpipe690-owned-")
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
	const size = 40 << 20
	const request = 1 << 20
	v, e := s.VolumeCreate(size, VolumeGeometry{Block: block})
	if e != nil {
		t.Fatal(e)
	}
	session, e := s.VolumeOpenSession(v.Volume, v.Gen, [16]byte{6, 9})
	if e != nil {
		t.Fatal(e)
	}
	backlogVol690.Lock()
	backlogVol690.counts = map[string][]time.Duration{}
	backlogVol690.active = true
	backlogVol690.Unlock()
	start := time.Now()
	var walls []time.Duration
	want := make([]byte, size)
	for i := 0; i < size/request; i++ {
		at := i * request
		from := i * 277019 % (len(raw) - request + 1)
		copy(want[at:at+request], raw[from:from+request])
		a := time.Now()
		if n, e := session.WriteAt(want[at:at+request], int64(at)); e != nil || n != request {
			t.Fatal("native write", n, e)
		}
		if flush && i%4 == 3 {
			if e = session.Flush(); e != nil {
				t.Fatal(e)
			}
		}
		walls = append(walls, time.Since(a))
	}
	p, seq, e := session.Publish()
	if e != nil {
		t.Fatal(e)
	}
	elapsed := time.Since(start)
	st := session.Stats()
	if e = session.Close(); e != nil {
		t.Fatal(e)
	}
	backlogVol690.Lock()
	backlogVol690.active = false
	values := backlogVol690.counts
	backlogVol690.Unlock()
	slices.Sort(walls)
	t.Logf("volpipe690 medium=%s source=%s block=%d flush=%v wall=%s write_p50=%s write_p95=%s seq=%d gen=%d checkpoints=%d stalls=%d flushes=%d logbytes=%d blocks=%d nodes=%d", medium, filepath.Base(source), block, flush, elapsed, walls[len(walls)/2], walls[(len(walls)-1)*95/100], seq, p.Gen, st.Checkpoints, st.Stalls, st.Flushes, st.LogBytes, st.BlockBytes, st.NodeBytes)
	for _, label := range []string{"stage", "sink-put", "sink-flush", "writer-commit", "layer-commit", "checkpoint"} {
		var total time.Duration
		v := values[label]
		if len(v) == 0 {
			t.Fatal("phase missing", label)
		}
		for _, d := range v {
			total += d
		}
		slices.Sort(v)
		t.Logf("volpipe690 phase=%s calls=%d total=%s p50=%s p95=%s", label, len(v), total, v[len(v)/2], v[(len(v)-1)*95/100])
	}
	r, e := s.VolumeOpenReader(v.Volume, p.Gen)
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	got := make([]byte, request)
	for off := 0; off < size; off += request {
		n, e := r.ReadAt(got, int64(off))
		if e != nil && e != io.EOF || n != request || !bytes.Equal(got, want[off:off+request]) {
			t.Fatal("exact native published bytes", off, n, e)
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("deep", e, v.Issues)
	}
}
func TestBacklogNativeVolumePipeline690(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_690_ROOT")
	for _, medium := range []string{"tmpfs", "ext4"} {
		for _, source := range []string{filepath.Join(root, "fused684-study/qkv.safetensors"), filepath.Join(root, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")} {
			for _, block := range []int{4096, 65536} {
				for _, flush := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/%s/%d/%v", medium, filepath.Base(source), block, flush), func(t *testing.T) { vol690Profile(t, root, medium, source, block, flush) })
				}
			}
		}
	}
}
