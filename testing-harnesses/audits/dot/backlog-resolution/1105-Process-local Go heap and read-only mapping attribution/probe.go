package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"strconv"
	"strings"
	"syscall"
)

func snapshot(label string) {
	names := []string{"/memory/classes/heap/objects:bytes", "/memory/classes/heap/released:bytes", "/memory/classes/total:bytes", "/gc/heap/live:bytes"}
	sm := make([]metrics.Sample, len(names))
	for i := range names {
		sm[i].Name = names[i]
	}
	metrics.Read(sm)
	fmt.Printf("SAMPLE %s", label)
	for i, s := range sm {
		if s.Value.Kind() == metrics.KindUint64 {
			fmt.Printf(" %s=%d", names[i], s.Value.Uint64())
		}
	}
	f, e := os.Open("/proc/self/smaps_rollup")
	if e != nil {
		fmt.Printf(" smaps_error=%q\n", e)
		return
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		switch key {
		case "Rss", "Pss", "Pss_Anon", "Pss_File", "Pss_Shmem", "Private_Clean", "Private_Dirty", "Shared_Clean", "Shared_Dirty":
			a, e := strconv.ParseUint(fields[1], 10, 64)
			if e == nil {
				fmt.Printf(" %s=%d", key, a*1024)
			}
		}
	}
	fmt.Println()
}
func main() {
	mode, path := os.Args[1], os.Args[2]
	f, e := os.Open(path)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	fi, e := f.Stat()
	if e != nil {
		panic(e)
	}
	n := int(fi.Size())
	if n > 32<<20 {
		n = 32 << 20
	}
	runtime.GC()
	debug.FreeOSMemory()
	snapshot("before")
	var touch uint64
	switch mode {
	case "heap":
		b := make([]byte, n)
		for i := 0; i < len(b); i += 4096 {
			b[i] = byte(i / 4096)
			touch += uint64(b[i])
		}
		runtime.GC()
		snapshot("retained")
		runtime.KeepAlive(b)
		b = nil
	case "mmap":
		b, e := syscall.Mmap(int(f.Fd()), 0, n, syscall.PROT_READ, syscall.MAP_PRIVATE)
		if e != nil {
			panic(e)
		}
		for i := 0; i < len(b); i += 4096 {
			touch += uint64(b[i])
		}
		runtime.GC()
		snapshot("retained")
		if e = syscall.Munmap(b); e != nil {
			panic(e)
		}
	case "read":
		b := make([]byte, 64<<10)
		for left := n; left > 0; {
			k := min(left, len(b))
			got, e := io.ReadFull(f, b[:k])
			if e != nil {
				panic(e)
			}
			for i := 0; i < got; i += 4096 {
				touch += uint64(b[i])
			}
			left -= got
		}
		runtime.GC()
		snapshot("retained")
		runtime.KeepAlive(b)
	default:
		panic("unknown mode")
	}
	debug.FreeOSMemory()
	snapshot("released")
	fmt.Printf("MODE %s bytes=%d checksum=%d\n", mode, n, touch)
}
