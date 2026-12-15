package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func ma3688Shape() (label string, keys, width, rounds int) {
	if os.Getenv("MA3716_RACE") == "1" {
		return "small", 192, 32, 1
	}
	return "large", 512, 128, 5
}

func TestMA3716Seed(t *testing.T) {
	useProductionLayout(t)
	root := os.Getenv("MA3716_ROOT")
	if root == "" {
		t.Fatal("exact seed workspace required")
	}
	label, keys, width, _ := ma3688Shape()
	seed := filepath.Join(root, "seed-"+label)
	if _, e := os.Stat(filepath.Join(seed, "journal.sha256")); e == nil {
		return
	}
	tmp, e := os.MkdirTemp(root, "building-"+label+"-")
	mustOK(t, e)
	defer os.RemoveAll(tmp)
	d := filepath.Join(tmp, "archive")
	s, e := OpenStore(d)
	mustOK(t, e)
	mustOK(t, s.CreateBucket("b"))
	for i := 0; i < keys; i++ {
		key := fmt.Sprintf("archives/%04d", i)
		for j := 0; j <= width; j++ {
			_, e = s.PutObject("b", key, []byte(fmt.Sprintf("small-real-version-%d", j)), "text/plain", nil)
			mustOK(t, e)
		}
	}
	s.ns.wg.Wait()
	mustOK(t, s.nsPublishNow(1))
	s.ns.wg.Wait()
	mustOK(t, s.Close())
	sha := fmt.Sprintf("%x", sha256.Sum256(journalBytes(t, d)))
	mustOK(t, os.WriteFile(filepath.Join(tmp, "journal.sha256"), []byte(sha+"\n"), 0600))
	mustOK(t, os.Rename(tmp, seed))
	t.Logf("MA3688 seed %s original journal %s", label, sha)
}

func ma3716Physical(t *testing.T) int64 {
	data, e := os.ReadFile("/proc/self/io")
	if e != nil {
		t.Skip("process storage counters unavailable")
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "read_bytes:") {
			n, e := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(line, "read_bytes:")), 10, 64)
			mustOK(t, e)
			return n
		}
	}
	t.Skip("process read_bytes unavailable")
	return 0
}

func ma3716Resident(f *os.File) (int, error) {
	info, e := f.Stat()
	if e != nil {
		return -1, e
	}
	size := int(info.Size())
	if size == 0 {
		return 0, nil
	}
	buf, e := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if e != nil {
		return -1, e
	}
	defer syscall.Munmap(buf)
	p := os.Getpagesize()
	vec := make([]byte, (size+p-1)/p)
	_, _, errno := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&buf[0])), uintptr(size), uintptr(unsafe.Pointer(&vec[0])))
	runtime.KeepAlive(buf)
	runtime.KeepAlive(vec)
	if errno != 0 {
		return -1, errno
	}
	n := 0
	for _, v := range vec {
		if v&1 != 0 {
			n++
		}
	}
	return n, nil
}

func TestMA3732LiveHint(t *testing.T) {
	useProductionLayout(t)
	defer func() { ma3716Mode = 0 }()
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("diagnostic needs Linux amd64")
	}
	root := os.Getenv("MA3716_ROOT")
	label, _, _, _ := ma3688Shape()
	seed := filepath.Join(root, "seed-"+label)
	d := t.TempDir()
	copyTreeT(t, filepath.Join(seed, "archive"), d)
	expected, e := os.ReadFile(filepath.Join(seed, "journal.sha256"))
	mustOK(t, e)
	journal := journalBytes(t, d)
	if string(expected) != fmt.Sprintf("%x\n", sha256.Sum256(journal)) {
		t.Fatal("archive seed differs")
	}
	s, e := OpenStore(d)
	mustOK(t, e)
	defer s.Close()
	s.ns.wg.Wait()
	g := s.ns.gen
	if g == nil {
		t.Fatal("archive clone did not adopt generation")
	}
	fd := g.f
	mustOK(t, fd.Sync())
	other, e := os.Open(fd.Name())
	mustOK(t, e)
	defer other.Close()
	a, e := fd.Stat()
	mustOK(t, e)
	b, e := other.Stat()
	mustOK(t, e)
	if !os.SameFile(a, b) {
		t.Fatal("adopted descriptor and linked inode do not agree")
	}
	inode := a.Sys().(*syscall.Stat_t).Ino
	maps, e := os.ReadFile("/proc/self/maps")
	mustOK(t, e)
	matching := 0
	for _, line := range strings.Split(string(maps), "\n") {
		f := strings.Fields(line)
		if len(f) >= 6 && f[4] == strconv.FormatUint(inode, 10) && strings.HasSuffix(f[5], filepath.Base(fd.Name())) {
			matching++
		}
	}
	g.cache = &nsPageCache{}
	keep := 1
	opt := historyPruneOptions{Bucket: "b", Prefix: "archives/", KeepLast: &keep}
	base, e := s.PlanHistoryPrune(opt)
	mustOK(t, e)
	t.Logf("MA3732 descriptor size=%d maps=%d matchingName=%s", a.Size(), matching, filepath.Base(fd.Name()))
	runtime.GC()
	data := make([]byte, a.Size())
	n, e := fd.ReadAt(data, 0)
	mustOK(t, e)
	if n != len(data) {
		t.Fatal("short positive-control checkpoint")
	}
	checksum := sha256.Sum256(data)
	for _, probe := range []string{"plan", "direct"} {
		for _, mode := range []string{"warm", "live-fd", "independent-fd", "child"} {
			_, e := fd.ReadAt(data, 0)
			mustOK(t, e)
			if sha256.Sum256(data) != checksum {
				t.Fatal("immutable checkpoint changed")
			}
			before, e := ma3716Resident(fd)
			mustOK(t, e)
			switch mode {
			case "live-fd", "independent-fd":
				f := fd
				if mode == "independent-fd" {
					f = other
				}
				_, _, errno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
				if errno != 0 {
					t.Fatalf("hint: %v", errno)
				}
			case "child":
				cmd := exec.Command("python3", "-c", "import os,sys; p=os.open(sys.argv[1],os.O_RDONLY); os.posix_fadvise(p,0,0,os.POSIX_FADV_DONTNEED); os.close(p)", fd.Name())
				if o, e := cmd.CombinedOutput(); e != nil {
					t.Fatalf("child hint: %v %s", e, o)
				}
			}
			after, e := ma3716Resident(fd)
			mustOK(t, e)
			phys, page := ma3716Physical(t), g.reads.Load()
			if probe == "plan" {
				got, e := s.PlanHistoryPrune(opt)
				mustOK(t, e)
				if !reflect.DeepEqual(got, base) {
					t.Fatal("eviction hint changed result")
				}
			} else {
				_, e = fd.ReadAt(data, 0)
				mustOK(t, e)
				if sha256.Sum256(data) != checksum {
					t.Fatal("positive-control bytes changed")
				}
			}
			p2 := ma3716Physical(t)
			if p2 < phys {
				t.Fatal("device counter went backwards")
			}
			t.Logf("MA3732 result probe=%s hint=%s before=%d after=%d device=%d checked=%d", probe, mode, before, after, p2-phys, g.reads.Load()-page)
		}
	}
	if !bytes.Equal(journal, journalBytes(t, d)) {
		t.Fatal("live diagnosis changed journal")
	}
	t.Log("MA3732 exact: same-inode descriptor probes, complete plan parity and untouched journal")
}
