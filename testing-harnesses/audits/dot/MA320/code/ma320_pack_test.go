package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"
)

func TestMA320NativePayload(t *testing.T) {
	var logs []byte
	for i := 0; i < 4800; i++ {
		logs = fmt.Appendf(logs, "2026-12-01T04:30:%02dZ account=service stream=cache probe=segment status=200 size=%d gate=matched node=%d\n", i%60, 1+(i*319)%99997, (i/73)%170)
	}
	period := bytes.Repeat([]byte("telemetry\tobject_size\tstorage_mode\thash_slot\tjournal\n"), 9600)
	kvs := bytes.Repeat([]byte("key=a; mode=compact; deploy=test; config=baseline; current_bytes=0\n"), 4100)
	goFile := func(parts ...string) []byte {
		f := filepath.Join(append([]string{runtime.GOROOT()}, parts...)...)
		src, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		return src[:min(389120, len(src))]
	}
	fmt.Printf("MA320_SIZE %d\n", unsafe.Sizeof(lzrcPriceMemo320{}))
	for i, body := range [][]byte{logs, period, kvs, goFile("src", "runtime", "proc.go"), goFile("src", "net", "http", "server.go"), goFile("bin", "go")} {
		for _, shift := range []uint8{14, 16} {
			stock := &packCompressor{blockLog: shift}
			next := &packCompressor{blockLog: shift}
			want, ok0 := stock.ma320PackStock(body)
			got, ok1 := next.encodeNative(body)
			want = bytes.Clone(want)
			if ok0 != ok1 || !bytes.Equal(want, got) {
				t.Fatal(i, shift, ok0, ok1)
			}
			arms := []func([]byte) ([]byte, bool){stock.ma320PackStock, next.encodeNative, stock.ma320PackStock}
			for round := 0; round < 5; round++ {
				for j := 0; j < 3; j++ {
					arm := (j + round) % 3
					cpu := ma320CPUtime()
					at := time.Now()
					got, ok1 = arms[arm](body)
					wall := time.Since(at).Nanoseconds()
					cpu = ma320CPUtime() - cpu
					if ok0 != ok1 || !bytes.Equal(want, got) {
						t.Fatal(i, shift, arm)
					}
					fmt.Printf("MA320_PACK %d %d %d %d %d %d %d %t\n", i, shift, round, arm, wall, cpu, len(got), ok1)
				}
			}
		}
	}
}
