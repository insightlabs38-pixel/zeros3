package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma321CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA321NativeScan(t *testing.T) {
	for kind := 0; kind < 6; kind++ {
		dir := t.TempDir()
		path := filepath.Join(dir, "local")
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		r := rand.New(rand.NewSource(int64(321 + kind)))
		buf := make([]byte, 1<<20)
		switch kind {
		case 1:
			_, _ = r.Read(buf)
			if _, e = f.Write(buf[:19]); e != nil {
				t.Fatal(e)
			}
		case 2:
			for i := 0; i < 32; i++ {
				_, _ = r.Read(buf)
				if _, e = f.Write(buf); e != nil {
					t.Fatal(e)
				}
			}
		case 3:
			line := []byte("admission receipt storage bytes object credential test metadata" + string(rune(10)))
			text := bytes.Repeat(line, (len(buf)+len(line)-1)/len(line))
			for i := 0; i < 32; i++ {
				if _, e = f.Write(text[:len(buf)]); e != nil {
					t.Fatal(e)
				}
			}
		case 4, 5:
			bin := filepath.Join(runtime.GOROOT(), "bin", "go")
			if kind == 5 {
				bin = filepath.Join(runtime.GOROOT(), "src", "runtime", "proc.go")
			}
			b, e := os.ReadFile(bin)
			if e != nil {
				t.Fatal(e)
			}
			for size := 0; size < 32<<20; {
				n, err := f.Write(b[:min(len(b), (32<<20)-size)])
				if err != nil {
					t.Fatal(err)
				}
				size += n
			}
		}
		if e := f.Close(); e != nil {
			t.Fatal(e)
		}
		want, n, e := scanLocalFileStock321(path)
		if e != nil {
			t.Fatal(e)
		}
		got, m, e := scanLocalFileForSync(path)
		if e != nil || n != m || !reflect.DeepEqual(want, got) {
			t.Fatal(kind, n, m, e)
		}
		fmt.Printf("MA321_CORPUS %d %d %d\n", kind, n, len(want))
		count := 1
		if kind < 2 {
			count = 61
		}
		arms := []func(string) ([]syncLocalChunk, int64, error){scanLocalFileStock321, scanLocalFileForSync, scanLocalFileStock321}
		for round := 0; round < 7; round++ {
			for i := 0; i < 3; i++ {
				arm := (round + i) % 3
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				atCPU := ma321CPU()
				at := time.Now()
				for j := 0; j < count; j++ {
					got, m, e = arms[arm](path)
					if e != nil {
						t.Fatal(e)
					}
				}
				ns := time.Since(at).Nanoseconds() / int64(count)
				cpu := (ma321CPU() - atCPU) / int64(count)
				runtime.ReadMemStats(&b)
				if n != m || !reflect.DeepEqual(got, want) {
					t.Fatal(kind, round, arm)
				}
				fmt.Printf("MA321 %d %d %d %d %d %d %d\n", kind, round, arm, ns, cpu, (b.TotalAlloc-a.TotalAlloc)/uint64(count), (b.Mallocs-a.Mallocs)/uint64(count))
			}
		}
		if kind == 5 {
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			h := sha256.New()
			_, e = io.Copy(h, f)
			f.Close()
			if e != nil {
				t.Fatal(e)
			}
			fmt.Printf("MA321_PROVENANCE %x\n", h.Sum(nil))
		}
	}
	d := t.TempDir()
	for _, path := range []string{d, filepath.Join(d, "missing")} {
		a, n, e := scanLocalFileStock321(path)
		b, m, x := scanLocalFileForSync(path)
		if e == nil || x == nil || e.Error() != x.Error() || n != m || !reflect.DeepEqual(a, b) {
			t.Fatal(path, e, x)
		}
	}
}
