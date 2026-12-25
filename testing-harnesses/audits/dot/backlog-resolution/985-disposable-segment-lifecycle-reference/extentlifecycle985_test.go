package extentpool

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
)

type ext985 struct {
	ID              int
	Off, Len, Alloc int64
	SHA             [32]byte
}
type root985 struct {
	Generation int
	Extents    []ext985
}
type pointer985 struct {
	Name string
	SHA  [32]byte
}

func alloc985(n int64) int64 { return (n + 4095) / 4096 * 4096 }
func syncDir985(dir string) error {
	f, e := os.Open(dir)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
func durable985(dir, name string, data []byte) error {
	f, e := os.CreateTemp(dir, "pending-*.tmp")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if n, e := f.Write(data); e != nil || n != len(data) {
		f.Close()
		return fmt.Errorf("write %s: %d %v", name, n, e)
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	if e = os.Rename(f.Name(), filepath.Join(dir, name)); e != nil {
		return e
	}
	return syncDir985(dir)
}
func publishRoot985(dir string, r root985) (pointer985, error) {
	b, e := json.Marshal(r)
	if e != nil {
		return pointer985{}, e
	}
	name := fmt.Sprintf("root-%d.json", r.Generation)
	if e = durable985(dir, name, b); e != nil {
		return pointer985{}, e
	}
	return pointer985{Name: name, SHA: sha256.Sum256(b)}, nil
}
func publishPointer985(dir string, p pointer985) error {
	b, e := json.Marshal(p)
	if e != nil {
		return e
	}
	return durable985(dir, "CURRENT", b)
}
func loadRoot985(dir string) (root985, error) {
	var p pointer985
	var r root985
	b, e := os.ReadFile(filepath.Join(dir, "CURRENT"))
	if e != nil {
		return r, e
	}
	if e = json.Unmarshal(b, &p); e != nil {
		return r, e
	}
	if p.Name != "root-1.json" && p.Name != "root-2.json" {
		return r, fmt.Errorf("test root identity")
	}
	b, e = os.ReadFile(filepath.Join(dir, p.Name))
	if e != nil {
		return r, e
	}
	if sha256.Sum256(b) != p.SHA {
		return r, fmt.Errorf("test root checksum")
	}
	e = json.Unmarshal(b, &r)
	return r, e
}
func verify985(f *os.File, r root985) error {
	for _, v := range r.Extents {
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, v.Off, v.Len))
		if e != nil || n != v.Len || [32]byte(h.Sum(nil)) != v.SHA {
			return fmt.Errorf("generation %d extent %d: %v", r.Generation, v.ID, e)
		}
	}
	return nil
}
func writeExtent985(f *os.File, src []byte, id int, off int64) (ext985, error) {
	n := int64(12<<10) + int64(id%5)*1237
	b := make([]byte, n)
	start := (id * 7919) % len(src)
	for i := range b {
		b[i] = src[(start+i)%len(src)]
	}
	if z, e := f.WriteAt(b, off); e != nil || z != len(b) {
		return ext985{}, fmt.Errorf("scratch write: %v", e)
	}
	return ext985{id, off, n, alloc985(n), sha256.Sum256(b)}, nil
}
func readonly985(t *testing.T, dir string, gen int) {
	t.Helper()
	r, e := loadRoot985(dir)
	if e != nil || r.Generation != gen {
		t.Fatal("reopen exact generation", gen, r, e)
	}
	f, e := os.Open(filepath.Join(dir, "own-pool.bin"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if e = verify985(f, r); e != nil {
		t.Fatal(e)
	}
}
func prepare985(t *testing.T, dir string, src []byte) root985 {
	t.Helper()
	f, e := os.OpenFile(filepath.Join(dir, "own-pool.bin"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r := root985{Generation: 1}
	var at int64
	for i := 0; i < 24; i++ {
		x, e := writeExtent985(f, src, i, at)
		if e != nil {
			t.Fatal(e)
		}
		r.Extents = append(r.Extents, x)
		at += x.Alloc
	}
	if e = f.Truncate(at); e != nil {
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	p, e := publishRoot985(dir, r)
	if e != nil {
		t.Fatal(e)
	}
	if e = publishPointer985(dir, p); e != nil {
		t.Fatal(e)
	}
	return r
}
func make2_985(t *testing.T, dir string, f *os.File, src []byte, r root985) root985 {
	t.Helper()
	n := root985{Generation: 2}
	var at int64
	for i, x := range r.Extents {
		at = max(at, x.Off+x.Alloc)
		if i%2 == 1 {
			n.Extents = append(n.Extents, x)
		}
	}
	for i := 24; i < 36; i++ {
		x, e := writeExtent985(f, src, i, at)
		if e != nil {
			t.Fatal(e)
		}
		n.Extents = append(n.Extents, x)
		at += x.Alloc
	}
	if e := f.Truncate(at); e != nil {
		t.Fatal(e)
	}
	if e := f.Sync(); e != nil {
		t.Fatal(e)
	}
	return n
}
func punch985(f *os.File, v ext985) error { return syscall.Fallocate(int(f.Fd()), 3, v.Off, v.Alloc) }
func TestExtentLifecycleChild985(t *testing.T) {
	dir := os.Getenv("ZEROS3_985_CHILD_DIR")
	if dir == "" {
		t.Skip("helper")
	}
	src, e := os.ReadFile(os.Getenv("ZEROS3_985_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	cut := os.Getenv("ZEROS3_985_CUT")
	r, e := loadRoot985(dir)
	if e != nil || r.Generation != 1 {
		t.Fatal(e)
	}
	f, e := os.OpenFile(filepath.Join(dir, "own-pool.bin"), os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	n := make2_985(t, dir, f, src, r)
	if cut == "data-synced" {
		os.Exit(85)
	}
	p, e := publishRoot985(dir, n)
	if e != nil {
		t.Fatal(e)
	}
	if cut == "descriptor-synced" {
		os.Exit(85)
	}
	if e = publishPointer985(dir, p); e != nil {
		t.Fatal(e)
	}
	if cut == "pointer-synced" {
		os.Exit(85)
	}
	for i, v := range r.Extents {
		if i%2 == 0 {
			if e = punch985(f, v); e != nil {
				t.Fatal(e)
			}
			if i == 0 && cut == "first-expired-released" {
				os.Exit(85)
			}
		}
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	if cut == "release-synced" {
		os.Exit(85)
	}
	t.Fatal("unexpected child cut")
}
func TestExtentLifecycle985(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_985_ROOT")
	source := filepath.Join(w, "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt")
	src, e := os.ReadFile(source)
	if e != nil || len(src) == 0 {
		t.Fatal(e)
	}
	for _, cut := range []string{"data-synced", "descriptor-synced", "pointer-synced", "first-expired-released", "release-synced"} {
		t.Run(cut, func(t *testing.T) {
			dir := t.TempDir()
			prepare985(t, dir, src)
			cmd := exec.Command(os.Args[0], "-test.run", "^TestExtentLifecycleChild985$", "-test.v")
			cmd.Env = append(os.Environ(), "ZEROS3_985_CHILD_DIR="+dir, "ZEROS3_985_SOURCE="+source, "ZEROS3_985_CUT="+cut)
			b, e := cmd.CombinedOutput()
			exit, ok := e.(*exec.ExitError)
			if !ok || exit.ExitCode() != 85 {
				t.Fatalf("helper must end at named cut: %v %s", e, b)
			}
			gen := 2
			if strings.HasPrefix(cut, "data") || strings.HasPrefix(cut, "descriptor") {
				gen = 1
			}
			readonly985(t, dir, gen)
			t.Logf("owned-cut=%s recovered-generation=%d", cut, gen)
		})
	}
	// Separate ordinary concurrent read pin. Pin ownership protects the
	// exact original record bytes, not just a logical generation number.
	dir := t.TempDir()
	old := prepare985(t, dir, src)
	f, e := os.OpenFile(filepath.Join(dir, "own-pool.bin"), os.O_RDWR, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var mu sync.RWMutex
	var pins int
	mu.Lock()
	pins++
	mu.Unlock()
	done := make(chan struct{})
	proceed := make(chan struct{})
	readerErr := make(chan error, 1)
	go func() {
		readerErr <- verify985(f, old)
		<-proceed
		readerErr <- verify985(f, old)
		mu.Lock()
		pins--
		mu.Unlock()
		close(done)
	}()
	if e = <-readerErr; e != nil {
		t.Fatal(e)
	}
	n := make2_985(t, dir, f, src, old)
	p, e := publishRoot985(dir, n)
	if e != nil {
		t.Fatal(e)
	}
	if e = publishPointer985(dir, p); e != nil {
		t.Fatal(e)
	}
	collect := func() (int, error) {
		mu.Lock()
		defer mu.Unlock()
		if pins != 0 {
			return 0, nil
		}
		count := 0
		for i, v := range old.Extents {
			if i%2 == 0 {
				if e := punch985(f, v); e != nil {
					return count, e
				}
				count++
			}
		}
		return count, f.Sync()
	}
	if n, e := collect(); e != nil || n != 0 {
		t.Fatal("reader pin", n, e)
	}
	if e = verify985(f, n); e != nil {
		t.Fatal(e)
	}
	close(proceed)
	if e = <-readerErr; e != nil {
		t.Fatal(e)
	}
	<-done
	before, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if c, e := collect(); e != nil || c != 12 {
		t.Fatal("released owned extents", c, e)
	}
	after, e := f.Stat()
	if e != nil {
		t.Fatal(e)
	}
	if e = verify985(f, n); e != nil {
		t.Fatal(e)
	}
	readonly985(t, dir, 2)
	t.Logf("owned pin and release: before=%d after=%d", before.Sys().(*syscall.Stat_t).Blocks*512, after.Sys().(*syscall.Stat_t).Blocks*512)
}
