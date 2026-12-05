package main

import (
	"crypto/sha256"
	"fmt"
	"github.com/klauspost/compress/s2"
	"os"
	"path/filepath"
)

func main() {
	for _, name := range []string{"fare", "mixed", "pressure"} {
		src, err := os.ReadFile(filepath.Join(os.Args[1], name+".body"))
		if err != nil {
			panic(err)
		}
		for _, mode := range []struct {
			name string
			enc  func([]byte, []byte) []byte
		}{
			{"s2", s2.EncodeSnappy},
			{"s2better", s2.EncodeSnappyBetter},
			{"s2best", s2.EncodeSnappyBest},
		} {
			b := mode.enc(nil, src)
			k := mode.name + "-" + name + ".snappy"
			if err = os.WriteFile(filepath.Join(os.Args[2], k), b, 0644); err != nil {
				panic(err)
			}
			fmt.Printf("%s\t%d\t%d\t%x\t%x\n", k, len(src), len(b), sha256.Sum256(src), sha256.Sum256(b))
		}
	}
}
