package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type fd492Record struct {
	b []byte
	s [32]byte
}

func fd492Stage(s *Store, rows []fd492Record, capOpen int) ([]casStaged, []*os.File, error) {
	files := make([]casStaged, 0, len(rows))
	fds := make([]*os.File, len(rows))
	cleanup := func() {
		for _, f := range fds {
			if f != nil {
				f.Close()
			}
		}
		for _, p := range files {
			os.Remove(p.tmp)
		}
	}
	for i, r := range rows {
		if i >= capOpen {
			p, e := s.casStage(r.b)
			if e != nil {
				cleanup()
				return nil, nil, e
			}
			files = append(files, casStaged{sum: r.s, tmp: p})
			continue
		}
		f, e := os.CreateTemp(filepath.Join(s.root, "tmp"), "cas-*.tmp")
		if e != nil {
			cleanup()
			return nil, nil, e
		}
		fds[i] = f
		files = append(files, casStaged{sum: r.s, tmp: f.Name()})
		if n, e := f.Write(r.b); e != nil || n != len(r.b) {
			cleanup()
			return nil, nil, fmt.Errorf("stage write %d: %v", n, e)
		}
	}
	return files, fds, nil
}
func fd492Flush(s *Store, files []casStaged, fds []*os.File) error {
	// Same native directory and file durability barriers; retain only some
	// existing file descriptors instead of closing/reopening them for fsync.
	type result struct {
		made []string
		err  error
	}
	dirs := make(chan result, 1)
	go func() { made, e := s.casEnsureShardDirs(files); dirs <- result{made, e} }()
	e := forEachBounded(len(files), casSyncWorkers, func(i int) error {
		if fds[i] == nil {
			return fsyncPath(files[i].tmp)
		}
		e := fds[i].Sync()
		ce := fds[i].Close()
		fds[i] = nil
		if e != nil {
			return e
		}
		return ce
	})
	d := <-dirs
	if e == nil {
		e = d.err
	}
	for _, f := range fds {
		if f != nil {
			f.Close()
		}
	}
	if e != nil {
		for _, p := range files {
			os.Remove(p.tmp)
		}
		s.casRemoveDirs(d.made)
		return e
	}
	return s.casPublishWith(files, false, d.made)
}
func TestBacklogFDStage492(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "elf116-corpus/rg-15.1.0.elf"))
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("source_sha=%x", sha256.Sum256(src))
	for _, lane := range []struct{ label, parent string }{{"tmpfs", ""}, {"workspace", root}} {
		for _, count := range []int{32, 128} {
			var rows []fd492Record
			seen := map[[32]byte]bool{}
			for i := 0; len(rows) < count; i++ {
				off := i * 7919 % (len(src) - 4096)
				b := bytes.Clone(src[off : off+4096])
				d := sha256.Sum256(b)
				if !seen[d] {
					seen[d] = true
					rows = append(rows, fd492Record{b, d})
				}
			}
			for rep := 0; rep < 4; rep++ {
				for j := 0; j < 3; j++ {
					capOpen := []int{0, 16, 64}[(rep+j)%3]
					func() {
						dir, e := os.MkdirTemp(lane.parent, "zs-fdstage492-")
						if e != nil {
							t.Fatal(e)
						}
						defer os.RemoveAll(dir)
						var fs syscall.Statfs_t
						if e = syscall.Statfs(dir, &fs); e != nil {
							t.Fatal(e)
						}
						// No exhaustion testing: leave substantial workspace reserve,
						// valid small (<=512KiB logical) batch only.
						if int64(fs.Bavail)*int64(fs.Bsize) < 16<<20 {
							t.Skip("insufficient local scratch reserve")
						}
						s, e := OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						defer func() { s.Close() }()
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						at := time.Now()
						files, fds, e := fd492Stage(s, rows, capOpen)
						if e != nil {
							t.Fatal(e)
						}
						stage := time.Since(at)
						at = time.Now()
						if capOpen == 0 {
							e = s.casFlushFiles(files)
						} else {
							e = fd492Flush(s, files, fds)
						}
						flush := time.Since(at)
						if e != nil {
							t.Fatal(e)
						}
						runtime.ReadMemStats(&b)
						for _, r := range rows {
							body, e := s.casRead(r.s)
							if e != nil || !bytes.Equal(body, r.b) {
								t.Fatal("ordinary CAS exact", e)
							}
						}
						if e = s.Close(); e != nil {
							t.Fatal(e)
						}
						s, e = OpenStore(dir)
						if e != nil {
							t.Fatal(e)
						}
						for _, r := range rows {
							body, e := s.casRead(r.s)
							if e != nil || !bytes.Equal(body, r.b) {
								t.Fatal("ordinary CAS reopen exact", e)
							}
						}
						t.Logf("lane=%s fs_type=%x count=%d rep=%d cap=%d retained=%d stage=%s flush=%s alloc=%d", lane.label, fs.Type, count, rep, capOpen, min(capOpen, count), stage, flush, b.TotalAlloc-a.TotalAlloc)
					}()
				}
			}
		}
	}
}
