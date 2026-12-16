//go:build linux

package main

import (
	"io"
	"os"
	"syscall"
	"testing"
	"unsafe"
)

// This affects only the newly-created test pack. It verifies residency;
// POSIX_FADV_DONTNEED returning nil is not a coldness guarantee.
func ma4220SetCache(t *testing.T, path, temp string) (have, pages int) {
	t.Helper()
	f, e := os.Open(path)
	mustOK(t, e)
	defer f.Close()
	st, e := f.Stat()
	mustOK(t, e)
	if st.Size() <= 0 || st.Size() > 64<<20 {
		t.Fatal("unexpected pack fixture size", st.Size())
	}
	var fs syscall.Statfs_t
	mustOK(t, syscall.Fstatfs(int(f.Fd()), &fs))
	if fs.Type != 0xef53 {
		t.Fatalf("need ext4 fixture, got %x", fs.Type)
	}
	if temp == "cold" {
		mustOK(t, f.Sync())
		_, _, eno := syscall.Syscall6(syscall.SYS_FADVISE64, f.Fd(), 0, 0, 4, 0, 0)
		if eno != 0 {
			t.Fatal("eviction advice", eno)
		}
	} else {
		n, e := io.Copy(io.Discard, f)
		if e != nil || n != st.Size() {
			t.Fatal("warm priming", n, e)
		}
	}
	buf, e := syscall.Mmap(int(f.Fd()), 0, int(st.Size()), syscall.PROT_READ, syscall.MAP_SHARED)
	mustOK(t, e)
	defer syscall.Munmap(buf)
	page := os.Getpagesize()
	pages = (len(buf) + page - 1) / page
	vec := make([]byte, pages)
	_, _, eno := syscall.Syscall(syscall.SYS_MINCORE, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), uintptr(unsafe.Pointer(&vec[0])))
	if eno != 0 {
		t.Fatal("residency snapshot", eno)
	}
	for _, v := range vec {
		have += int(v & 1)
	}
	if temp == "cold" && have != 0 || temp == "warm" && have != pages {
		t.Fatalf("unverified %s cache state: %d/%d", temp, have, pages)
	}
	return
}
