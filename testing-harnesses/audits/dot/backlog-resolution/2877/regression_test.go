package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"
)

func concatLargeRangeStock2877(c *repCall, m *repMember, pos, off, end int64, w io.Writer) error {
	lo, hi := max(off-pos, 0), min(end-pos, m.Size)
	buf := make([]byte, 64<<10)
	for at := lo; at < hi; {
		n := int(min(int64(len(buf)), hi-at))
		if err := repReadFull(c.env.Src, m.SHA, buf[:n], at); err != nil {
			return err
		}
		if _, err := w.Write(buf[:n]); err != nil {
			return err
		}
		at += int64(n)
	}
	return nil
}

type slowRangeWriter2871 struct {
	b       bytes.Buffer
	first   bool
	ready   chan<- struct{}
	release <-chan struct{}
}

func (w *slowRangeWriter2871) Write(p []byte) (int, error) {
	if !w.first {
		w.first = true
		w.ready <- struct{}{}
		<-w.release
	}
	return w.b.Write(p)
}
func TestBacklogNativeRangeStagingBound2877(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("archive"))
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	size := max(384<<10, repDirectMax+1024)
	for i := 0; i < 32; i++ {
		off := i * 99507 % (len(raw) - size)
		must(tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("source-%03d.go", i), Size: int64(size), Mode: 0644, Format: tar.FormatUSTAR}))
		_, e = tw.Write(raw[off : off+size])
		must(e)
	}
	must(tw.Close())
	body := buf.Bytes()
	n, e := s.PutObject("archive", "input.tar", body, "application/x-tar", nil)
	must(e)
	m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
	must(e)
	root, floor, e := s.repConstructAt(m, nil, nil, 0, true)
	must(e)
	must(s.publishRepRootAt(root, floor))
	if len(root.Descs) < 16 {
		t.Fatal("real virtual root geometry", len(root.Descs))
	}
	src := s.newRepSource(root.Descs, nil)
	env := &repEnv{Src: src, Limits: repProdLimits}
	nn, digest, e := env.reconstruct(root.Rep, io.Discard)
	must(e)
	src.close()
	if nn != int64(len(body)) || digest != sha256.Sum256(body) {
		t.Fatal("actual native root proof")
	}
	type q struct {
		m        repMember
		off, end int64
		want     []byte
	}
	var queries []q
	for id, d := range root.Descs {
		if d.Size < 256<<10 {
			continue
		}
		i := len(queries)
		count := []int64{4096, 4096, 32768, 65536, 262144}[i%5]
		off := int64(12345+i*719) % (d.Size - count)
		b := make([]byte, count)
		ss := s.newRepSource(root.Descs, nil)
		k, e := ss.ReadAt(id, b, off)
		must(e)
		ss.close()
		if k != len(b) {
			t.Fatal("actual native source sample")
		}
		queries = append(queries, q{repMember{SHA: id, Size: d.Size}, off, off + count, b})
		if len(queries) == 24 {
			break
		}
	}
	if len(queries) < 16 {
		t.Fatal("actual mixed range fixtures", len(queries))
	}
	hold := s.maintRun.hold()
	defer hold()
	measure := func() uint64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	for rep := 0; rep < 3; rep++ {
		for j := 0; j < 2; j++ {
			mode := (rep + j) % 2
			s.purgeReadCaches()
			before := measure()
			var m0, m1 runtime.MemStats
			runtime.ReadMemStats(&m0)
			at := time.Now()
			ready := make(chan struct{}, len(queries))
			release := make(chan struct{})
			result := make(chan error, len(queries))
			var wg sync.WaitGroup
			for _, x := range queries {
				wg.Add(1)
				go func(x q) {
					defer wg.Done()
					ss := s.newRepSource(root.Descs, nil)
					defer ss.close()
					call := &repCall{env: &repEnv{Src: ss, Limits: repProdLimits, Cache: s.repCache()}}
					w := &slowRangeWriter2871{ready: ready, release: release}
					var e error
					if mode == 0 {
						e = concatLargeRangeStock2877(call, &x.m, 0, x.off, x.end, w)
					} else {
						e = concatLargeRange(call, &x.m, 0, x.off, x.end, w)
					}
					if e == nil && !bytes.Equal(w.b.Bytes(), x.want) {
						e = fmt.Errorf("native exact selected bytes differ")
					}
					result <- e
				}(x)
			}
			for range queries {
				select {
				case <-ready:
				case e := <-result:
					close(release)
					wg.Wait()
					t.Fatal("native range finished before blocking", e)
				case <-time.After(30 * time.Second):
					close(release)
					wg.Wait()
					t.Fatal("slow native writer did not reach barrier")
				}
			}
			blocked := measure()
			close(release)
			wg.Wait()
			close(result)
			for e := range result {
				must(e)
			}
			wall := time.Since(at)
			runtime.ReadMemStats(&m1)
			after := measure()
			t.Logf("actual mixed native virtual ranges mode=%d rep=%d clients=%d blocked heap delta=%d final heap delta=%d alloc=%d wall=%s", mode, rep, len(queries), int64(blocked)-int64(before), int64(after)-int64(before), m1.TotalAlloc-m0.TotalAlloc, wall)
		}
	}
	for _, off := range []int64{0, 12345, int64(len(body)) / 2, int64(len(body)) - 4096} {
		end := min(int64(len(body))-1, off+4095)
		r, e := s.repOpenReader(m, byteRange{off, end})
		must(e)
		if r == nil {
			t.Fatal("ordinary representation path fell back")
		}
		var out bytes.Buffer
		for {
			p, e := r.next()
			out.Write(p)
			if e == io.EOF {
				break
			}
			must(e)
		}
		r.close()
		if !bytes.Equal(out.Bytes(), body[off:end+1]) {
			t.Fatal("native ordinary range")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
