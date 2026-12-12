// Standalone ext4 bench, not a ZeroS3 layout or migration tool.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"
)

const count = 1024
const batch = 32

type row struct {
	body []byte
	hex  string
}
type result struct {
	ns   int64
	dirs int
	err  error
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func syncDir(p string) error {
	f, e := os.Open(p)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
func stage(p string, body []byte) error {
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	n, e := f.Write(body)
	if e == nil && n != len(body) {
		e = fmt.Errorf("short write")
	}
	if e == nil {
		e = f.Sync()
	}
	if ce := f.Close(); e == nil {
		e = ce
	}
	return e
}
func dpath(root, h string, bits int) string {
	switch bits {
	case 0:
		return root
	case 8:
		return filepath.Join(root, h[:2])
	case 16:
		return filepath.Join(root, h[:2], h[2:4])
	default:
		panic("unknown model")
	}
}
func prep(d string, items []row, bits int) (int, int) {
	parents := map[string]bool{}
	added := 0
	for _, r := range items {
		p := dpath(d, r.hex, bits)
		if bits == 0 {
			break
		}
		if bits == 16 {
			parent := filepath.Dir(p)
			if e := os.Mkdir(parent, 0700); e == nil {
				parents[d] = true
				added++
			} else if !os.IsExist(e) {
				must(e)
			}
		}
		if e := os.Mkdir(p, 0700); e == nil {
			parents[filepath.Dir(p)] = true
			added++
		} else if !os.IsExist(e) {
			must(e)
		}
	}
	if bits == 16 {
		if _, ok := parents[d]; ok {
			must(syncDir(d))
			delete(parents, d)
			for p := range parents {
				must(syncDir(p))
			}
			return added, len(parents) + 1
		}
	}
	for p := range parents {
		must(syncDir(p))
	}
	return added, len(parents)
}
func job(d, tmp string, items []row, bits int) result {
	start := time.Now()
	dirs := map[string]bool{}
	for _, r := range items {
		if e := stage(filepath.Join(tmp, r.hex), r.body); e != nil {
			return result{err: e}
		}
	}
	for _, r := range items {
		dir := dpath(d, r.hex, bits)
		if e := os.Rename(filepath.Join(tmp, r.hex), filepath.Join(dir, r.hex)); e != nil {
			return result{err: e}
		}
		dirs[dir] = true
	}
	for dir := range dirs {
		if e := syncDir(dir); e != nil {
			return result{err: e}
		}
	}
	return result{ns: time.Since(start).Nanoseconds(), dirs: len(dirs)}
}
func arm(scratch string, items []row, bits, clients, rep int) {
	root, e := os.MkdirTemp(scratch, "ext4-durable-")
	must(e)
	defer func() { must(os.RemoveAll(root)) }()
	d, tmp := filepath.Join(root, "chunks"), filepath.Join(root, "tmp")
	must(os.Mkdir(d, 0700))
	must(os.Mkdir(tmp, 0700))
	must(syncDir(root))
	start := time.Now()
	added, parentSync := prep(d, items, bits)
	dirNs := time.Since(start).Nanoseconds()
	start = time.Now()
	var wg sync.WaitGroup
	out := make(chan result, len(items)/batch)
	for c := range clients {
		wg.Go(func() {
			for i := c * batch; i < len(items); i += clients * batch {
				out <- job(d, tmp, items[i:i+batch], bits)
			}
		})
	}
	wg.Wait()
	close(out)
	writeNs := time.Since(start).Nanoseconds()
	var ns []int64
	syncs := 0
	for p := range out {
		must(p.err)
		ns = append(ns, p.ns)
		syncs += p.dirs
	}
	if len(ns) != count/batch {
		panic("incorrect batch count")
	}
	slices.Sort(ns)
	for _, r := range items {
		got, e := os.ReadFile(filepath.Join(dpath(d, r.hex, bits), r.hex))
		must(e)
		if !bytes.Equal(got, r.body) {
			panic("replay mismatch")
		}
	}
	es, e := os.ReadDir(tmp)
	must(e)
	if len(es) != 0 {
		panic("staging not empty")
	}
	fmt.Printf("LR593 bits=%d clients=%d rep=%d created_dirs=%d parent_sync=%d post_rename_sync=%d setup_ns=%d write_ns=%d batch_p95_ns=%d exact=%d\n", bits, clients, rep, added, parentSync, syncs, dirNs, writeNs, ns[(95*len(ns)+99)/100-1], len(items))
}
func main() {
	if len(os.Args) != 2 {
		panic("specify ext4 scratch directory")
	}
	runtime.GOMAXPROCS(8)
	items := make([]row, count)
	for i := range items {
		p := make([]byte, 8192)
		for j := 0; j < len(p); j += 32 {
			h := sha256.Sum256([]byte(fmt.Sprintf("LR593/%d/%d", i, j)))
			copy(p[j:], h[:])
		}
		items[i] = row{p, fmt.Sprintf("%x", sha256.Sum256(p))}
	}
	for _, clients := range []int{1, 8} {
		for rep, order := range [][3]int{{0, 8, 16}, {8, 16, 0}, {16, 0, 8}} {
			for _, bits := range order {
				arm(os.Args[1], items, bits, clients, rep)
			}
		}
	}
}
