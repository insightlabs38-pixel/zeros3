package main

import (
	"bytes"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
)

type io505Counter struct{ Calls, Bytes int64 }

var io505Mutex sync.Mutex
var io505Stats = map[string]io505Counter{}

type io505Reader struct {
	r           io.ReaderAt
	phase, path string
}

func (r io505Reader) ReadAt(p []byte, off int64) (int, error) {
	return io505Read(r.r, r.phase, r.path, p, off)
}
func io505Read(r io.ReaderAt, phase, path string, p []byte, off int64) (int, error) {
	n, e := r.ReadAt(p, off)
	io505Mutex.Lock()
	k := phase + " " + path
	v := io505Stats[k]
	v.Calls++
	v.Bytes += int64(n)
	io505Stats[k] = v
	io505Mutex.Unlock()
	return n, e
}
func io505Reset() { io505Mutex.Lock(); clear(io505Stats); io505Mutex.Unlock() }
func io505Snapshot(t *testing.T, root, phase string) {
	io505Mutex.Lock()
	defer io505Mutex.Unlock()
	for k, v := range io505Stats {
		t.Logf("phase=%s logical_file=%s calls=%d logical_bytes=%d", phase, strings.ReplaceAll(k, root, "<fixture>"), v.Calls, v.Bytes)
	}
}
func io505Proc(t *testing.T) map[string]int64 {
	t.Helper()
	b, e := os.ReadFile("/proc/self/io")
	if e != nil {
		t.Fatal(e)
	}
	v := map[string]int64{}
	for _, l := range strings.Split(string(b), "\n") {
		k, s, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		x, e := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		v[k] = x
	}
	return v
}
func TestBacklogSegmentIO505(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"))
	if e != nil {
		t.Fatal(e)
	}
	if len(raw) < 256<<10 {
		t.Fatal("real text corpus short")
	}
	for _, kind := range []string{"text", "random"} {
		for _, cold := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-hint-%t", kind, cold), func(t *testing.T) {
				var fs syscall.Statfs_t
				if e := syscall.Statfs(root, &fs); e != nil {
					t.Fatal(e)
				}
				if int64(fs.Bavail)*int64(fs.Bsize) < 20<<20 {
					t.Skip("bounded local extfs fixture reserve")
				}
				dir, e := os.MkdirTemp(root, "zs-segmentio505-")
				if e != nil {
					t.Fatal(e)
				}
				defer os.RemoveAll(dir)
				s, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				if s.segs == nil {
					t.Fatal("native production segment layout not active")
				}
				if e = s.CreateBucket("b"); e != nil {
					t.Fatal(e)
				}
				rng := rand.New(rand.NewSource(505))
				want := map[string][]byte{}
				io505Reset()
				start := io505Proc(t)
				for i := 0; i < 256; i++ {
					k := fmt.Sprintf("data/%04d", i%64)
					b := make([]byte, 16<<10)
					if kind == "random" {
						rng.Read(b)
					} else {
						off := (i % 64) * 997 % (len(raw) - len(b))
						copy(b, raw[off:off+len(b)])
						copy(b[100:], fmt.Sprintf("revision-%06d", i))
					}
					func() {
						defer s.beginOp()()
						ing, x := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b))})
						if x != nil {
							t.Fatal(x)
						}
						if _, x = s.commitIngested("b", k, ing, "application/octet-stream", nil, putCondition{}); x != nil {
							t.Fatal(x)
						}
					}()
					want[k] = b
				}
				beforeHint := io505Proc(t)
				io505Snapshot(t, dir, "write")
				files, e := os.ReadDir(filepath.Join(dir, segDirName))
				if e != nil {
					t.Fatal(e)
				}
				var segBytes int64
				hints := 0
				var hintErrors []string
				for _, entry := range files {
					if entry.IsDir() {
						continue
					}
					path := filepath.Join(dir, segDirName, entry.Name())
					f, e := os.Open(path)
					if e != nil {
						t.Fatal(e)
					}
					st, e := f.Stat()
					if e != nil {
						t.Fatal(e)
					}
					segBytes += st.Size()
					if cold {
						// Standard advisory eviction of pages of this owned scratch file only.
						_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
						if errno == 0 {
							hints++
						} else {
							hintErrors = append(hintErrors, errno.Error())
						}
					}
					f.Close()
				}
				if segBytes == 0 {
					t.Fatal("no actual segment bytes")
				}
				io505Reset()
				before := io505Proc(t)
				s.sealSegments()
				after := io505Proc(t)
				io505Snapshot(t, dir, "seal")
				t.Logf("fs=%x kind=%s hint_requested=%t hint_success=%d hint_errors=%v segment_file_bytes=%d write_process_read_bytes=%d write_process_rchar=%d seal_process_read_bytes=%d seal_process_rchar=%d", fs.Type, kind, cold, hints, hintErrors, segBytes, beforeHint["read_bytes"]-start["read_bytes"], beforeHint["rchar"]-start["rchar"], after["read_bytes"]-before["read_bytes"], after["rchar"]-before["rchar"])
				io505Mutex.Lock()
				count := 0
				for k := range io505Stats {
					if strings.HasPrefix(k, "segment-body ") {
						count++
					}
				}
				io505Mutex.Unlock()
				if count == 0 {
					t.Fatal("native segment proof not exercised")
				}
				for k, b := range want {
					_, m, e := s.headServed("b", k)
					if e != nil {
						t.Fatal(k, e)
					}
					got, e := s.readServedRange(m, 0, int64(len(b)))
					if e != nil || !bytes.Equal(b, got) {
						t.Fatal("exact object", k, e)
					}
				}
				v, e := s.Verify(true)
				if e != nil || !v.OK() {
					t.Fatal("full native verify", e, v.Issues)
				}
				if e = s.Close(); e != nil {
					t.Fatal(e)
				}
				s2, e := OpenStore(dir)
				if e != nil {
					t.Fatal(e)
				}
				defer s2.Close()
				for k, b := range want {
					_, m, e := s2.headServed("b", k)
					if e != nil {
						t.Fatal(k, e)
					}
					got, e := s2.readServedRange(m, 0, int64(len(b)))
					if e != nil || !bytes.Equal(b, got) {
						t.Fatal("exact reopen", k, e)
					}
				}
			})
		}
	}
}
