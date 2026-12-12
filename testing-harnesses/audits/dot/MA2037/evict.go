package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func used(path string) int64 {
	st, e := os.Stat(path)
	if e != nil {
		return 0
	}
	return st.Sys().(*syscall.Stat_t).Blocks * 512
}
func sequence(root string, n int, batched bool) ([]string, int64) {
	dir, e := os.MkdirTemp(root, "untracked-cache-")
	if e != nil {
		panic(e)
	}
	defer os.RemoveAll(dir)
	var fs syscall.Statfs_t
	if e = syscall.Statfs(dir, &fs); e != nil || fs.Type != 0xef53 {
		panic("ext4 required")
	}
	var sum int64
	data := make([]byte, 4096)
	key := func(i int) string { return fmt.Sprintf("file%05d.rpc", i) }
	for i := range n {
		p := filepath.Join(dir, key(i))
		if e = os.WriteFile(p, data, 0600); e != nil {
			panic(e)
		}
		sum += used(p)
	}
	if sum != int64(n)*4096 {
		panic("fixture physical accounting")
	}
	keep, target := key(0), sum/2
	rounds, removed := 0, 0
	start := time.Now()
	for sum > target {
		entries, e := os.ReadDir(dir)
		if e != nil {
			panic(e)
		}
		rounds++
		found := false
		for _, in := range entries {
			if in.Name() == keep || !strings.HasSuffix(in.Name(), ".rpc") {
				continue
			}
			p := filepath.Join(dir, in.Name())
			sum -= used(p)
			if e = os.Remove(p); e != nil {
				panic(e)
			}
			found = true
			removed++
			if !batched || sum <= target {
				break
			}
		}
		if !found {
			panic("cache unexpectedly exhausted")
		}
	}
	elapsed := time.Since(start)
	files, e := os.ReadDir(dir)
	if e != nil {
		panic(e)
	}
	var names []string
	var physical int64
	for _, f := range files {
		names = append(names, f.Name())
		physical += used(filepath.Join(dir, f.Name()))
	}
	if !slices.Contains(names, keep) || sum != physical || physical != target {
		panic("wrong victims or accounting")
	}
	fmt.Printf("MA2037 row files=%d batched=%t scans=%d removed=%d ns=%d\n", n, batched, rounds, removed, elapsed.Nanoseconds())
	return names, sum
}
func main() {
	for _, n := range []int{128, 1024, 4096} {
		for rep := range 2 {
			a, x := sequence(os.Args[1], n, rep%2 == 0)
			b, y := sequence(os.Args[1], n, rep%2 != 0)
			if x != y || !slices.Equal(a, b) {
				panic("stock and batched survivors differ")
			}
		}
	}
}
