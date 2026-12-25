package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Local CPU-only reference for a streaming sink; this is not a device API or a change to native transport.
type ckStage1136 struct {
	total, received int64
	head            []byte
	layout          *repSTFile
	dst             map[string][]byte
	idx             int
	pos             int64
}

func (s *ckStage1136) Write(p []byte) (int, error) {
	n := len(p)
	if s.received+int64(n) > s.total {
		return 0, io.ErrShortWrite
	}
	for s.layout == nil {
		need := int64(8)
		if len(s.head) >= 8 {
			h := binary.LittleEndian.Uint64(s.head[:8])
			if h > 100000000 || h > uint64(s.total-8) {
				return 0, fmt.Errorf("header bounds")
			}
			need = 8 + int64(h)
		}
		k := min(int64(len(p)), need-int64(len(s.head)))
		s.head = append(s.head, p[:k]...)
		p = p[k:]
		if int64(len(s.head)) < need || len(s.head) == 8 {
			if len(p) == 0 {
				s.received += int64(n)
				return n, nil
			}
			continue
		}
		f, e := repSTParse(bytes.NewReader(s.head), s.total, repSTOptions{})
		if e != nil {
			return 0, e
		}
		s.layout = f
		s.dst = make(map[string][]byte, len(f.Tensors))
		for _, x := range f.Tensors {
			s.dst[x.Name] = make([]byte, x.Size())
		}
	}
	for len(p) > 0 {
		if s.idx >= len(s.layout.Tensors) {
			return 0, io.ErrShortWrite
		}
		x := s.layout.Tensors[s.idx]
		if x.End == s.pos {
			s.idx++
			continue
		}
		b := s.dst[x.Name]
		k := copy(b[s.pos-x.Begin:], p)
		if k == 0 {
			return 0, io.ErrShortWrite
		}
		p = p[k:]
		s.pos += int64(k)
	}
	s.received += int64(n)
	return n, nil
}

type ckFragment1136 struct {
	w io.Writer
	n int
}

func (f ckFragment1136) Write(p []byte) (int, error) {
	total := 0
	for len(p) > 0 {
		k := min(f.n, len(p))
		n, e := f.w.Write(p[:k])
		total += n
		if e != nil {
			return total, e
		}
		if n != k {
			return total, io.ErrShortWrite
		}
		p = p[k:]
	}
	return total, nil
}
func TestBacklogCKStage1136(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_1136_ROOT")
	for _, m := range []struct{ name, sha string }{{"base-qkv.safetensors", "db11b2e63335e52fee44adc7058b459926296664c92a967f429db6c61aa8fed3"}, {"instruct-qkv.safetensors", "19618577644f98fdfab8d6c2f14605f129a370927c3b1312e6f97933f1c61678"}} {
		t.Run(m.name, func(t *testing.T) {
			p := filepath.Join(root, "ckshard700-native", m.name)
			raw, e := os.ReadFile(p)
			if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != m.sha {
				t.Fatal("real source", e)
			}
			tensors := woven677Load(t, p)
			host := t.TempDir()
			woven677Write(t, host, tensors, 8)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			a, e := s.CheckpointSave(host, "", 0, nil, false, false)
			if e != nil {
				t.Fatal(e)
			}
			r, e := s.CheckpointOpen(a.Root.Tree, a.Root.Gen)
			if e != nil {
				t.Fatal(e)
			}
			defer r.Close()
			if e = r.r.Check(); e != nil {
				t.Fatal(e)
			}
			boxes, e := r.Match(func(*CheckpointTensor) bool { return true })
			if e != nil {
				t.Fatal(e)
			}
			verify := func(dst map[string][]byte) {
				if len(dst) != len(tensors) {
					t.Fatal("count")
				}
				for _, x := range tensors {
					if !bytes.Equal(dst[x.name], x.data) {
						t.Fatal("actual bytes", x.name)
					}
				}
			}
			stock := func() (map[string][]byte, int64, error) {
				var b bytes.Buffer
				var size int64
				if e := r.WriteSafetensors(&b, boxes, func(n int64) { size = n }); e != nil {
					return nil, 0, e
				}
				f, e := repSTParse(bytes.NewReader(b.Bytes()), size, repSTOptions{})
				if e != nil {
					return nil, 0, e
				}
				dst := map[string][]byte{}
				for _, x := range f.Tensors {
					dst[x.Name] = bytes.Clone(b.Bytes()[f.DataStart+x.Begin : f.DataStart+x.End])
				}
				return dst, size, nil
			}
			candidate := func(fragment int) (map[string][]byte, int64, error) {
				var sink ckStage1136
				e := r.WriteSafetensors(ckFragment1136{&sink, fragment}, boxes, func(n int64) { sink.total = n })
				if e != nil || sink.layout == nil || sink.received != sink.total || sink.pos != sink.layout.DataLen {
					return nil, 0, fmt.Errorf("complete sink: %v", e)
				}
				return sink.dst, sink.total, nil
			}
			x, size, e := stock()
			if e != nil {
				t.Fatal(e)
			}
			verify(x)
			for _, f := range []int{7, 1021, 64 << 10, 4 << 20} {
				y, z, e := candidate(f)
				if e != nil || z != size {
					t.Fatal(f, z, e)
				}
				verify(y)
			}
			for round := 0; round < 4; round++ {
				for arm := 0; arm < 2; arm++ {
					direct := (round+arm)%2 == 1
					runtime.GC()
					var x, y runtime.MemStats
					runtime.ReadMemStats(&x)
					at := time.Now()
					for i := 0; i < 3; i++ {
						var d map[string][]byte
						var e error
						if direct {
							d, _, e = candidate(64 << 10)
						} else {
							d, _, e = stock()
						}
						if e != nil {
							t.Fatal(e)
						}
						verify(d)
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&y)
					t.Logf("ckstage1136 direct=%t round=%d reps=3 bytes=%d alloc=%d ns=%d", direct, round, size, y.TotalAlloc-x.TotalAlloc, elapsed.Nanoseconds())
				}
			}
		})
	}
}
