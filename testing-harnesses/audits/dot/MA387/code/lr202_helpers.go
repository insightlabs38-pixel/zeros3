package main

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

type lr202Row struct {
	key   string
	value objectEntry
}

func lr202Rows(shape int) []lr202Row {
	r := make([]lr202Row, 16384)
	for i := range r {
		k := fmt.Sprintf("tree/%04d/object-%08d", i/64, i)
		if shape != 0 {
			k += "/" + strings.Repeat("path-", i%21)
		}
		m := i
		if shape == 0 {
			m %= 128
		}
		r[i] = lr202Row{k, objectEntry{manifestUUID: fmt.Sprintf("00000000-0000-7000-8000-%012x", m), manifestSHA256: sha256.Sum256([]byte(fmt.Sprint(m))),
			size: int64(i%8+1) * 4096, contentType: "application/octet-stream", etag: "opaque"}}
	}
	return r
}
