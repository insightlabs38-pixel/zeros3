package main

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type row struct {
	Name                  string
	Offset, Size, Shuffle int
	PlainBytes            int    `json:"plain_bytes"`
	PlainSHA              string `json:"plain_sha256"`
}

func main() {
	b, e := os.ReadFile(os.Args[1])
	if e != nil {
		panic(e)
	}
	j, e := os.ReadFile(os.Args[2])
	if e != nil {
		panic(e)
	}
	var rows []row
	if json.Unmarshal(j, &rows) != nil {
		panic("geometry")
	}
	var input, output int
	for _, q := range rows {
		if q.Offset < 0 || q.Size < 0 || q.Offset > len(b)-q.Size {
			panic("range")
		}
		r, e := zlib.NewReader(bytes.NewReader(b[q.Offset : q.Offset+q.Size]))
		if e != nil {
			panic(e)
		}
		raw, e := io.ReadAll(io.LimitReader(r, int64(q.PlainBytes)+1))
		if e != nil || r.Close() != nil || len(raw) != q.PlainBytes {
			panic("zlib size")
		}
		if q.Shuffle > 1 {
			n := len(raw) / q.Shuffle
			dst := make([]byte, len(raw))
			for i := 0; i < n; i++ {
				for j := 0; j < q.Shuffle; j++ {
					dst[i*q.Shuffle+j] = raw[j*n+i]
				}
			}
			copy(dst[n*q.Shuffle:], raw[n*q.Shuffle:])
			raw = dst
		}
		h := sha256.Sum256(raw)
		if hex.EncodeToString(h[:]) != q.PlainSHA {
			panic(q.Name)
		}
		input += q.Size
		output += len(raw)
	}
	fmt.Printf("actual standard Go zlib and independent byte-plane exact %d chunks encoded=%d decoded=%d\n", len(rows), input, output)
}
