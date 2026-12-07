package main

// Counters: /proc/<pid>/{io,stat,status}, /proc/diskstats (guest block layer of
// the store's device), and store allocation by file class (st_blocks*512).

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

type Proc struct {
	UserS, SysS                           float64
	RSSKB, HWMKB                          int64
	RChar, WChar, SysCR, SysCW            int64
	ReadBytes, WriteBytes, CancelledWrite int64
	CtxVol, CtxInvol                      int64
}

func kvFile(path string, fn func(k string, v int64)) {
	fh, err := os.Open(path)
	if err != nil {
		return
	}
	defer fh.Close()
	sc := bufio.NewScanner(fh)
	for sc.Scan() {
		l := sc.Text()
		i := strings.Index(l, ":")
		if i < 0 {
			continue
		}
		v := strings.Fields(strings.TrimSpace(l[i+1:]))
		if len(v) == 0 {
			continue
		}
		n, _ := strconv.ParseInt(v[0], 10, 64)
		fn(l[:i], n)
	}
}

func readProc(pid int) Proc {
	var p Proc
	if b, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid)); err == nil {
		s := string(b)
		s = s[strings.LastIndex(s, ")")+2:]
		f := strings.Fields(s)
		ut, _ := strconv.ParseFloat(f[11], 64)
		st, _ := strconv.ParseFloat(f[12], 64)
		p.UserS, p.SysS = ut/100, st/100
	}
	kvFile(fmt.Sprintf("/proc/%d/status", pid), func(k string, v int64) {
		switch k {
		case "VmRSS":
			p.RSSKB = v
		case "VmHWM":
			p.HWMKB = v
		case "voluntary_ctxt_switches":
			p.CtxVol = v
		case "nonvoluntary_ctxt_switches":
			p.CtxInvol = v
		}
	})
	kvFile(fmt.Sprintf("/proc/%d/io", pid), func(k string, v int64) {
		switch k {
		case "rchar":
			p.RChar = v
		case "wchar":
			p.WChar = v
		case "syscr":
			p.SysCR = v
		case "syscw":
			p.SysCW = v
		case "read_bytes":
			p.ReadBytes = v
		case "write_bytes":
			p.WriteBytes = v
		case "cancelled_write_bytes":
			p.CancelledWrite = v
		}
	})
	return p
}

func (a Proc) Sub(b Proc) Proc {
	a.UserS -= b.UserS
	a.SysS -= b.SysS
	a.RChar -= b.RChar
	a.WChar -= b.WChar
	a.SysCR -= b.SysCR
	a.SysCW -= b.SysCW
	a.ReadBytes -= b.ReadBytes
	a.WriteBytes -= b.WriteBytes
	a.CancelledWrite -= b.CancelledWrite
	a.CtxVol -= b.CtxVol
	a.CtxInvol -= b.CtxInvol
	return a
}

// Disk is the guest block-layer view of one device (/proc/diskstats fields 1-17).
// The VM runs only this harness, so deltas are attributable to it plus a small
// idle background (measured separately). It is not media traffic.
type Disk struct {
	Reads, SectorsR, Writes, SectorsW, WriteMS, Flushes, FlushMS int64
}

func readDisk(dev string) Disk {
	var d Disk
	b, err := os.ReadFile("/proc/diskstats")
	if err != nil {
		return d
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) >= 20 && f[2] == dev {
			g := func(i int) int64 { n, _ := strconv.ParseInt(f[i], 10, 64); return n }
			d = Disk{Reads: g(3), SectorsR: g(5), Writes: g(7), SectorsW: g(9), WriteMS: g(10), Flushes: g(18), FlushMS: g(19)}
		}
	}
	return d
}

func (a Disk) Sub(b Disk) Disk {
	return Disk{a.Reads - b.Reads, a.SectorsR - b.SectorsR, a.Writes - b.Writes, a.SectorsW - b.SectorsW,
		a.WriteMS - b.WriteMS, a.Flushes - b.Flushes, a.FlushMS - b.FlushMS}
}

// Alloc is store allocation (st_blocks*512) and logical size per class.
type Alloc struct {
	AllocTotal int64               `json:"alloc_total"`
	SizeTotal  int64               `json:"size_total"`
	Files      int                 `json:"files"`
	Dirs       int                 `json:"dirs"`
	ByClass    map[string][3]int64 `json:"by_class"` // alloc, size, files
}

func classOf(rel string) string {
	p := strings.Split(filepath.ToSlash(rel), "/")
	if len(p) == 1 {
		return "root:" + p[0]
	}
	switch p[0] {
	case "journal":
		if len(p) >= 3 {
			return "journal/" + p[1]
		}
		return "journal:" + p[len(p)-1]
	}
	return p[0]
}

func storeAlloc(root string) Alloc {
	a := Alloc{ByClass: map[string][3]int64{}}
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok {
			return nil
		}
		al := st.Blocks * 512
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			a.Dirs++
			a.AllocTotal += al
			c := a.ByClass["dirs"]
			c[0] += al
			c[2]++
			a.ByClass["dirs"] = c
			return nil
		}
		a.Files++
		a.AllocTotal += al
		a.SizeTotal += fi.Size()
		cl := classOf(rel)
		c := a.ByClass[cl]
		c[0] += al
		c[1] += fi.Size()
		c[2]++
		a.ByClass[cl] = c
		return nil
	})
	return a
}

// waitNoReap waits for pid to exit without reaping it, so /proc/<pid>/io can be
// read with the child's final counters (waitid WEXITED|WNOWAIT).
func waitNoReap(pid int) error {
	var info [128]byte
	const pPID, wEXITED, wNOWAIT = 1, 4, 0x01000000
	for {
		_, _, e := syscall.Syscall6(syscall.SYS_WAITID, pPID, uintptr(pid), uintptr(unsafe.Pointer(&info[0])), wEXITED|wNOWAIT, 0, 0)
		if e == syscall.EINTR {
			continue
		}
		if e != 0 {
			return e
		}
		return nil
	}
}
