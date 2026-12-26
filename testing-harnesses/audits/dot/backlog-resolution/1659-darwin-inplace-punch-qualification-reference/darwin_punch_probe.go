// Independent local scratch probe. No ZeroS3 source or filesystem is edited.
// Run only on an actual macOS host with a chosen disposable test volume.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

func main() {
	if runtime.GOOS != "darwin" {
		fmt.Println("not Darwin: runtime probe skipped")
		return
	}
	dir := ""
	if len(os.Args) == 2 {
		dir = os.Args[1]
	}
	f, e := os.CreateTemp(dir, "zeros3-punch-probe-")
	if e != nil {
		panic(e)
	}
	defer os.Remove(f.Name())
	defer f.Close()
	var st syscall.Statfs_t
	if e = syscall.Fstatfs(int(f.Fd()), &st); e != nil {
		panic(e)
	}
	align := int64(st.Bsize)
	if align <= 0 || align > 1<<20 {
		panic("unexpected filesystem block size")
	}
	n := align * 8
	original := bytes.Repeat([]byte{0x5a}, int(n))
	if x, e := f.WriteAt(original, 0); e != nil || int64(x) != n {
		panic(fmt.Sprint(x, e))
	}
	if e = f.Sync(); e != nil {
		panic(e)
	}
	fi, e := f.Stat()
	if e != nil {
		panic(e)
	}
	before := fi.Sys().(*syscall.Stat_t).Blocks
	// XNU fpunchhole_t has two 32-bit fields followed by two 64-bit signed
	// off_t fields. fcntl command 99, exact aligned interior, no flags.
	var arg [24]byte
	binary.NativeEndian.PutUint64(arg[8:], uint64(align*2))
	binary.NativeEndian.PutUint64(arg[16:], uint64(align*4))
	_, _, eno := syscall.Syscall(syscall.SYS_FCNTL, f.Fd(), 99, uintptr(unsafe.Pointer(&arg[0])))
	runtime.KeepAlive(&arg)
	runtime.KeepAlive(f)
	if eno != 0 {
		fmt.Printf("native punch refused: %v (no fallback or pass claim)\n", eno)
		panic("native punch unavailable")
	}
	if e = f.Sync(); e != nil {
		panic(e)
	}
	got := make([]byte, len(original))
	if x, e := f.ReadAt(got, 0); e != nil || int64(x) != n {
		panic(fmt.Sprint(x, e))
	}
	want := bytes.Clone(original)
	clear(want[align*2 : align*6])
	if !bytes.Equal(got, want) {
		panic("exact punch and untouched bytes failed")
	}
	after, e := f.Stat()
	if e != nil {
		panic(e)
	}
	if after.Size() != n || !os.SameFile(fi, after) {
		panic("inode or logical length changed")
	}
	fmt.Printf("Darwin block=%d allocation_before=%d allocation_after=%d logical=%d exact=true\n", align, before*512, after.Sys().(*syscall.Stat_t).Blocks*512, n)
}
