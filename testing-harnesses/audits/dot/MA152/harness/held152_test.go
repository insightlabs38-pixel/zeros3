package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestMA152HeldoutGate(t *testing.T) {
	dir := os.Getenv("MA152_INPUTS")
	if dir == "" {
		t.Skip("set MA152_INPUTS to the frozen inputs")
	}
	type source struct {
		name, path string
		zipped     bool
	}
	var inputs []source
	for _, name := range []string{"Apache", "OpenSSH", "HDFS", "OpenStack", "Hadoop", "Linux"} {
		p := filepath.Join(dir, name+"_2k.log")
		inputs = append(inputs, source{name, p, false}, source{name + "-gzip", p, true})
	}
	inputs = append(inputs, source{"selected-engine", os.Getenv("MA152_ENGINE"), false}, source{"go-amd64", os.Getenv("MA152_TOOLCHAIN"), false})
	for _, x := range inputs {
		raw, e := os.ReadFile(x.path)
		if e != nil {
			t.Fatal(x.name, e)
		}
		if x.zipped {
			var sb bytes.Buffer
			w := gzip.NewWriter(&sb)
			if _, e = w.Write(raw); e != nil {
				t.Fatal(e)
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			raw = sb.Bytes()
		}
		fmt.Printf("INPUT152\t%s\t%d\t%x\n", x.name, len(raw), sha256.Sum256(raw))
		windows := (len(raw) + 65535) / 65536
		count := min(windows, 12)
		enc := newBlockCompressor(true, nativeBlockLog)
		enc.native = true
		for j := range count {
			pos := (j * windows / count) * 65536
			chunk := raw[pos:min(len(raw), pos+65536)]
			n := min(len(chunk), 16<<10)
			front, back := lzrcWorthTrying(chunk[:n]), lzrcWorthTrying(chunk[len(chunk)-n:])
			stored, codec := enc.encode(chunk)
			sum := sha256.Sum256(chunk)
			plain, e := decodePackPayloadD(codec, stored, uint32(len(chunk)), sum, nil, nil, true)
			if e != nil || !bytes.Equal(plain, chunk) {
				t.Fatal("native estimator did not restore exact bytes", x.name, j, e)
			}
			fmt.Printf("GATE152\t%s\t%d\t%t\t%t\t%d\t%d\t%d\n", x.name, j, front, back, len(chunk), len(stored), codec)
		}
	}
}
