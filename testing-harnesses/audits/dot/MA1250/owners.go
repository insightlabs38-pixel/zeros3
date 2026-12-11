package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime"
	"slices"
	"sort"
	"strings"
	"syscall"
)

const capOwners = 64

type event struct {
	pack int
	root string
}
type one struct {
	root     string
	overflow map[string]struct{}
}
type three struct {
	small    [3]string
	overflow map[string]struct{}
}

func hashSorted(roots []string) string {
	if len(roots) > capOwners {
		return "shared"
	}
	sort.Strings(roots)
	h := sha256.New()
	for _, r := range roots {
		h.Write([]byte(r))
		h.Write([]byte{0xff})
	}
	return hex.EncodeToString(h.Sum(nil))
}
func hashMap(roots map[string]struct{}) string {
	if len(roots) > capOwners {
		return "shared"
	}
	return hashSorted(slices.Collect(maps.Keys(roots)))
}
func stock(in []event, size int) []string {
	by := map[int]map[string]struct{}{}
	for _, e := range in {
		m := by[e.pack]
		if m == nil {
			m = map[string]struct{}{}
			by[e.pack] = m
		}
		if len(m) <= capOwners {
			m[e.root] = struct{}{}
		}
	}
	ids := make([]string, size)
	for i := range ids {
		ids[i] = hashMap(by[i])
	}
	return ids
}
func inline1(in []event, size int) []string {
	by := map[int]one{}
	for _, e := range in {
		o := by[e.pack]
		if o.overflow != nil {
			if len(o.overflow) <= capOwners {
				o.overflow[e.root] = struct{}{}
			}
		} else if o.root == "" {
			o.root = e.root
			by[e.pack] = o
		} else if o.root != e.root {
			o.overflow = map[string]struct{}{o.root: {}, e.root: {}}
			by[e.pack] = o
		}
	}
	ids := make([]string, size)
	for i := range ids {
		o := by[i]
		if o.overflow != nil {
			ids[i] = hashMap(o.overflow)
		} else if o.root != "" {
			ids[i] = hashSorted([]string{o.root})
		} else {
			ids[i] = hashSorted(nil)
		}
	}
	return ids
}
func inline3(in []event, size int) []string {
	by := map[int]three{}
	for _, e := range in {
		o := by[e.pack]
		if o.overflow != nil {
			if len(o.overflow) <= capOwners {
				o.overflow[e.root] = struct{}{}
			}
			continue
		}
		done := false
		for j, key := range o.small {
			if key == e.root {
				done = true
				break
			}
			if key == "" {
				o.small[j] = e.root
				by[e.pack] = o
				done = true
				break
			}
		}
		if !done {
			o.overflow = map[string]struct{}{o.small[0]: {}, o.small[1]: {}, o.small[2]: {}, e.root: {}}
			by[e.pack] = o
		}
	}
	ids := make([]string, size)
	for i := range ids {
		o := by[i]
		if o.overflow != nil {
			ids[i] = hashMap(o.overflow)
		} else {
			n := 0
			for n < len(o.small) && o.small[n] != "" {
				n++
			}
			ids[i] = hashSorted(o.small[:n])
		}
	}
	return ids
}
func fileRoots(path string) []string {
	f, e := os.Open(path)
	if e != nil {
		panic(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		panic(e)
	}
	defer z.Close()
	tr := tar.NewReader(z)
	var roots []string
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			panic(e)
		}
		if h.Typeflag != tar.TypeReg {
			continue
		}
		roots = append(roots, fmt.Sprintf("%s\x00repo\x00%s", []string{"current", "history", "snapshot", "multipart"}[len(roots)%4], h.Name))
	}
	return roots
}
func plan(roots []string, size, shape int) []event {
	var events []event
	for p := range size {
		if p%127 == 0 {
			continue
		}
		n := 1
		if shape == 1 {
			n = 1 + (p * 17 % 11)
			if p%9 == 0 {
				n = 65
			}
		}
		if shape == 2 {
			n = 64 + (p % 3)
		}
		if shape == 3 {
			n = 1 + p%3
		}
		for j := range n {
			k := roots[(p*113+j*17)%len(roots)]
			events = append(events, event{p, k})
			if j%5 == 0 {
				events = append(events, event{p, k})
			}
		}
	}
	return events
}
func cpu() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func main() {
	roots := fileRoots(os.Args[1])
	if len(roots) < 512 {
		panic("archive corpus too small")
	}
	var fns = []func([]event, int) []string{stock, inline1, inline3}
	for _, size := range []int{1024, 8192} {
		for shape := range 4 {
			trace := plan(roots, size, shape)
			expected := stock(trace, size)
			shared := 0
			for _, v := range expected {
				if v == "shared" {
					shared++
				}
			}
			stamp := sha256.Sum256([]byte(strings.Join(expected, "\n")))
			for pair := range 5 {
				for arm := range 3 {
					mode := (pair + arm) % 3
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := cpu()
					var got []string
					for range 4 {
						got = fns[mode](trace, size)
					}
					elapsed := cpu() - start
					runtime.ReadMemStats(&z)
					if !slices.Equal(expected, got) {
						panic("cohort mismatch")
					}
					fmt.Printf("size=%d shape=%d shared=%d events=%d pair=%d mode=%d cpu=%d alloc=%d stamp=%x\n", size, shape, shared, len(trace), pair, mode, elapsed, z.TotalAlloc-a.TotalAlloc, stamp)
				}
			}
		}
	}
}
