// Standalone, healthy local compiler-cache payload reference derived from
// exact DF175 readGocacheBody and the Go 1.27 stdlib base64 writer.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func stock(br *bufio.Reader, size int) ([]byte, error) {
	for {
		b, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		if b == '"' {
			break
		}
		if b != '\n' && b != '\r' && b != ' ' {
			return nil, fmt.Errorf("body delimiter")
		}
	}
	body := make([]byte, base64.StdEncoding.EncodedLen(size)+1)
	if _, err := io.ReadFull(br, body); err != nil {
		return nil, err
	}
	if body[len(body)-1] != '"' {
		return nil, fmt.Errorf("body delimiter")
	}
	d := make([]byte, base64.StdEncoding.DecodedLen(len(body)-1))
	n, err := base64.StdEncoding.Decode(d, body[:len(body)-1])
	return d[:n], err
}

// Healthy protocol reference. Decode a bounded aligned piece at a time into
// the final result; no claim about malformed protocol handling or concurrency.
func candidate(br *bufio.Reader, size int, scratch []byte) ([]byte, error) {
	for {
		b, err := br.ReadByte()
		if err != nil {
			return nil, err
		}
		if b == '"' {
			break
		}
		if b != '\n' && b != '\r' && b != ' ' {
			return nil, fmt.Errorf("body delimiter")
		}
	}
	d := make([]byte, base64.StdEncoding.DecodedLen(base64.StdEncoding.EncodedLen(size)))
	remain := base64.StdEncoding.EncodedLen(size)
	at := 0
	for remain > 0 {
		k := min(len(scratch), remain)
		if _, err := io.ReadFull(br, scratch[:k]); err != nil {
			return nil, err
		}
		n, err := base64.StdEncoding.Decode(d[at:], scratch[:k])
		if err != nil {
			return nil, err
		}
		at += n
		remain -= k
	}
	q, err := br.ReadByte()
	if err != nil {
		return nil, err
	}
	if q != '"' || at != size {
		return nil, fmt.Errorf("body delimiter/count")
	}
	return d[:at], nil
}

type fixture struct {
	name      string
	raw, wire []byte
	sha       [32]byte
}

func main() {
	if len(os.Args) != 2 {
		panic("usage: prog path/to/1023/corpus")
	}
	fs, err := filepath.Glob(filepath.Join(os.Args[1], "*.a"))
	if err != nil || len(fs) != 32 {
		panic("corpus missing")
	}
	fixtures := make([]fixture, 0, len(fs))
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err != nil {
			panic(err)
		}
		sum := sha256.Sum256(b)
		if !strings.HasSuffix(filepath.Base(f), fmt.Sprintf("-%x.a", sum)) {
			panic("body pin")
		}
		var w bytes.Buffer
		w.WriteString("\n\"")
		enc := base64.NewEncoder(base64.StdEncoding, &w)
		if _, err = enc.Write(b); err != nil {
			panic(err)
		}
		if err = enc.Close(); err != nil {
			panic(err)
		}
		w.WriteString("\"\n")
		fixtures = append(fixtures, fixture{filepath.Base(f), b, w.Bytes(), sum})
	}
	for _, cohort := range []string{"dev", "hold"} {
		for trial := 0; trial < 5; trial++ {
			for j := 0; j < 4; j++ {
				mode := (j + trial) % 4
				sz := []int{0, 16 << 10, 64 << 10, 256 << 10}[mode]
				scratch := make([]byte, sz)
				reader := bufio.NewReaderSize(bytes.NewReader(nil), 256<<10)
				runtime.GC()
				var a, z runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var count, logical int
				for repeat := 0; repeat < 6; repeat++ {
					for _, f := range fixtures {
						if !strings.HasPrefix(f.name, cohort+"-") {
							continue
						}
						reader.Reset(bytes.NewReader(f.wire))
						var data []byte
						if mode == 0 {
							data, err = stock(reader, len(f.raw))
						} else {
							data, err = candidate(reader, len(f.raw), scratch)
						}
						if err != nil || !bytes.Equal(data, f.raw) || sha256.Sum256(data) != f.sha {
							panic("body identity")
						}
						// Verify each full healthy frame leaves the following newline intact.
						next, err := reader.ReadByte()
						if err != nil || next != '\n' {
							panic("frame cursor")
						}
						count++
						logical += len(data)
					}
				}
				runtime.ReadMemStats(&z)
				fmt.Printf("gocachebody1122 cohort=%s trial=%d mode=%d scratch=%d bodies=%d logical=%d wall_ns=%d alloc=%d\n", cohort, trial, mode, sz, count, logical, time.Since(start).Nanoseconds(), z.TotalAlloc-a.TotalAlloc)
			}
		}
	}
}
