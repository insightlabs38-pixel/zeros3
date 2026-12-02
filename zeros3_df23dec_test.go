package main

import (
	"os"
	"testing"
)

func BenchmarkDF23LZRCDecode(b *testing.B) {
	for _, f := range []string{"typescript-5.8.3.js", "bert-tiny.bin", "rg-14.1.0"} {
		data, err := os.ReadFile(os.Getenv("DF23_DIR") + "/" + f)
		if err != nil {
			b.Skip()
		}
		data = data[:2<<20]
		e := newLZRCEncoder()
		type blk struct{ src, enc []byte }
		var blocks []blk
		for i := 0; i < len(data); i += 32 << 10 {
			s := data[i:min(len(data), i+32<<10)]
			if enc, ok := e.encodeBlock(nil, s, len(s)-1); ok {
				blocks = append(blocks, blk{s, enc})
			}
		}
		win := make([]byte, 32<<10)
		b.Run(f, func(b *testing.B) {
			var n int64
			for _, x := range blocks {
				n += int64(len(x.src))
			}
			b.SetBytes(n)
			for b.Loop() {
				for _, x := range blocks {
					var m lzrcModel
					m.reset()
					if err := lzrcDecode(win[:len(x.src)], 0, x.enc, &m); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
