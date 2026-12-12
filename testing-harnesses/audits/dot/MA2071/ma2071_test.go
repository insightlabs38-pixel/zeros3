//go:build linux

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
)

type ma2071Memo struct {
	last      string
	bucketLen int
	m         map[string]string
}

func (m *ma2071Memo) key(bucket string, k []byte, mode int) string {
	if mode != 0 && len(m.last) == len(bucket)+1+len(k) && len(bucket) == m.bucketLen &&
		m.last[:len(bucket)] == bucket && m.last[len(bucket)+1:] == string(k) {
		return m.last
	}
	if mode == 2 && len(bucket)+1+len(k) <= 128 {
		var q [128]byte
		a := append(q[:0], bucket...)
		a = append(a, 0)
		a = append(a, k...)
		if hit, ok := m.m[string(a)]; ok {
			m.last, m.bucketLen = hit, len(bucket)
			return hit
		}
		if m.m == nil {
			m.m = make(map[string]string)
		}
		if len(m.m) >= 128 {
			clear(m.m)
		}
		key := string(a)
		m.m[key] = key
		m.last, m.bucketLen = key, len(bucket)
		return key
	}
	var sb strings.Builder
	sb.Grow(len(bucket) + 1 + len(k))
	sb.WriteString(bucket)
	sb.WriteByte(0)
	sb.Write(k)
	key := sb.String()
	if mode != 0 {
		m.last, m.bucketLen = key, len(bucket)
	}
	return key
}

var ma2071Sink string

func ma2071CPU(t *testing.T) int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		t.Fatal(e)
	}
	return r.Stime.Nano() + r.Utime.Nano()
}
func TestMA2071JournalNamespaceKeyReuse(t *testing.T) {
	families := []string{"curl", "nginx", "zstd"}
	if scope := os.Getenv("MA2071_FAMILIES"); scope != "" {
		families = strings.Split(scope, ",")
	}
	for _, family := range families {
		paths, e := filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"), family+"-*.tar.gz"))
		if e != nil || len(paths) != 4 {
			t.Fatal("archive fixture")
		}
		cur := lr651Tar(t, paths[3])
		prev := lr651Tar(t, paths[2])
		var names []string
		for k, v := range cur {
			if len(k) <= 120 && prev[k] != nil && !bytes.Equal(prev[k], v) {
				names = append(names, k)
			}
		}
		slices.Sort(names)
		if len(names) < 16 {
			t.Fatal("release-member panel too small", family, len(names))
		}
		panel := make([][]byte, min(512, len(names)))
		for i := range panel {
			panel[i] = []byte(names[i*(len(names)-1)/(len(panel)-1)])
		}
		for _, lane := range []string{"unique", "burst4", "round64", "roundwide"} {
			var trace [][]byte
			switch lane {
			case "unique":
				trace = panel
			case "burst4":
				for _, k := range panel {
					for range 4 {
						trace = append(trace, k)
					}
				}
			case "round64":
				for range 4 {
					trace = append(trace, panel[:min(64, len(panel))]...)
				}
			default:
				for range 4 {
					trace = append(trace, panel...)
				}
			}
			for mode := range 3 {
				var m ma2071Memo
				for _, k := range trace {
					if x := m.key("bucket", k, mode); x != nsKey("bucket", string(k)) {
						t.Fatal("changed canonical key")
					}
				}
			}
			for rep := range 7 {
				for arm := range 3 {
					mode := (rep + arm) % 3
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					c := ma2071CPU(t)
					now := time.Now()
					for range 256 {
						var m ma2071Memo
						for _, k := range trace {
							ma2071Sink = m.key("bucket", k, mode)
						}
					}
					cpu, wall := ma2071CPU(t)-c, time.Since(now)
					runtime.ReadMemStats(&b)
					t.Logf("MA2071 row family=%s lane=%s rep=%d mode=%d keys=%d cpu=%d wall=%d alloc=%d", family, lane, rep, mode, len(trace), cpu, wall.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
				}
			}
		}
	}
}
