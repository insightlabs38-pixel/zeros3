package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"time"
)

type route struct {
	name string
	call func(*syscall.Statfs_t) error
}

func main() {
	workspace := os.Args[1]
	for _, depth := range []int{0, 8, 24} {
		d, e := os.MkdirTemp(workspace, "ma2027-")
		if e != nil {
			panic(e)
		}
		func() {
			defer os.RemoveAll(d)
			nested := d
			for i := range depth {
				nested = filepath.Join(nested, fmt.Sprintf("nested-%02d", i))
			}
			if e = os.MkdirAll(nested, 0700); e != nil {
				panic(e)
			}
			f, e := os.Create(filepath.Join(nested, "test-cache.rpc"))
			if e != nil {
				panic(e)
			}
			defer f.Close()
			conn, e := f.SyscallConn()
			if e != nil {
				panic(e)
			}
			control := func(c syscall.RawConn, s *syscall.Statfs_t) error {
				var r error
				if e := c.Control(func(fd uintptr) { r = syscall.Fstatfs(int(fd), s) }); e != nil {
					return e
				}
				return r
			}
			plan := []route{
				{"path", func(s *syscall.Statfs_t) error { return syscall.Statfs(nested, s) }},
				{"fd_control", func(s *syscall.Statfs_t) error { return control(conn, s) }},
				{"fd_per_call", func(s *syscall.Statfs_t) error {
					c, e := f.SyscallConn()
					if e != nil {
						return e
					}
					return control(c, s)
				}},
			}
			var want syscall.Statfs_t
			if e = syscall.Statfs(nested, &want); e != nil || want.Type != 0xef53 {
				panic(fmt.Sprintf("not ext4: %x %v", want.Type, e))
			}
			results := make([][]int64, len(plan))
			for rep := range 6 {
				for i := range plan {
					j := (i + rep) % len(plan)
					p := plan[j]
					var state syscall.Statfs_t
					const iters = 10000
					begin := time.Now()
					for range iters {
						if e := p.call(&state); e != nil {
							panic(e)
						}
						if state.Type != want.Type || state.Blocks != want.Blocks || state.Bsize != want.Bsize || state.Fsid != want.Fsid {
							panic("descriptor changed filesystem")
						}
					}
					results[j] = append(results[j], time.Since(begin).Nanoseconds()/iters)
				}
			}
			for i, p := range plan {
				rows := results[i]
				sort.Slice(rows, func(a, b int) bool { return rows[a] < rows[b] })
				fmt.Printf("MA2027 depth=%d route=%s median_ns=%d runs=%v\n", depth, p.name, rows[len(rows)/2], rows)
			}
		}()
	}
}
