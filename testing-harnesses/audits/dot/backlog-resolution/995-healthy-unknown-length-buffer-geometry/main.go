package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

var errPeerResponseTooLarge = errors.New("peer response exceeds its size limit")

func readPeerBody(resp *http.Response, limit int64) ([]byte, error) {
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("%w (%d > %d bytes)", errPeerResponseTooLarge, resp.ContentLength, limit)
	}
	// DF59 (D59-T): chunks that double up to the bound, at most limit+1 bytes in
	// all, so a refused answer costs about the limit and is never concatenated; a
	// complete answer is copied once into an exact slice (a single chunk, such as
	// a declared length with its spare byte for EOF, is returned as is).
	// io.ReadAll over a LimitReader allocated about 2.4x the limit to refuse an
	// endless answer (4.9x in race builds).
	size := int64(512)
	if resp.ContentLength >= 0 {
		size = resp.ContentLength + 1
	}
	var chunks [][]byte
	var total int64 // bytes in chunks
	b := make([]byte, 0, min(size, limit+1))
	for {
		if len(b) == cap(b) {
			chunks, total = append(chunks, b), total+int64(len(b))
			b = make([]byte, 0, min(2*int64(cap(b)), limit+1-total))
		}
		n, err := resp.Body.Read(b[len(b):cap(b)])
		b = b[:len(b)+n]
		if err != nil && err != io.EOF {
			return nil, err
		}
		if total+int64(len(b)) > limit {
			return nil, fmt.Errorf("%w (%d bytes)", errPeerResponseTooLarge, limit)
		}
		if err == io.EOF {
			if chunks == nil {
				return b, nil
			}
			out := make([]byte, 0, total+int64(len(b)))
			for _, c := range chunks {
				out = append(out, c...)
			}
			return append(out, b...), nil
		}
	}
}

func readPeerBodyCapped995(resp *http.Response, limit, ceiling int64) ([]byte, error) {
	if resp.ContentLength > limit {
		return nil, fmt.Errorf("%w (%d > %d bytes)", errPeerResponseTooLarge, resp.ContentLength, limit)
	}
	// DF59 (D59-T): chunks that double up to the bound, at most limit+1 bytes in
	// all, so a refused answer costs about the limit and is never concatenated; a
	// complete answer is copied once into an exact slice (a single chunk, such as
	// a declared length with its spare byte for EOF, is returned as is).
	// io.ReadAll over a LimitReader allocated about 2.4x the limit to refuse an
	// endless answer (4.9x in race builds).
	size := int64(512)
	if resp.ContentLength >= 0 {
		size = resp.ContentLength + 1
	}
	var chunks [][]byte
	var total int64 // bytes in chunks
	b := make([]byte, 0, min(size, limit+1))
	for {
		if len(b) == cap(b) {
			chunks, total = append(chunks, b), total+int64(len(b))
			b = make([]byte, 0, min(2*int64(cap(b)), ceiling, limit+1-total))
		}
		n, err := resp.Body.Read(b[len(b):cap(b)])
		b = b[:len(b)+n]
		if err != nil && err != io.EOF {
			return nil, err
		}
		if total+int64(len(b)) > limit {
			return nil, fmt.Errorf("%w (%d bytes)", errPeerResponseTooLarge, limit)
		}
		if err == io.EOF {
			if chunks == nil {
				return b, nil
			}
			out := make([]byte, 0, total+int64(len(b)))
			for _, c := range chunks {
				out = append(out, c...)
			}
			return append(out, b...), nil
		}
	}
}

type chunk struct {
	SHA256 string `json:"sha256"`
	Length int    `json:"length"`
}
type descriptor struct {
	Protocol int     `json:"protocol"`
	CDC      string  `json:"cdc"`
	Hash     string  `json:"hash"`
	Bucket   string  `json:"bucket"`
	Key      string  `json:"key"`
	Size     int64   `json:"size"`
	Chunks   []chunk `json:"chunks"`
}
type fragmented struct {
	r    *bytes.Reader
	step int
}

func (f *fragmented) Read(b []byte) (int, error) { return f.r.Read(b[:min(len(b), f.step)]) }
func (f *fragmented) Close() error               { return nil }
func main() {
	raw, e := os.ReadFile(filepath.Join(os.Args[1], "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil {
		panic(e)
	}
	// Genuine source slices supply exact digest identities; repeated rows form
	// a controlled, healthy typed JSON geometry, not a captured native response.
	pool := make([]chunk, 64)
	for i := range pool {
		b := raw[i*16381 : i*16381+16384]
		h := sha256.Sum256(b)
		pool[i] = chunk{hex.EncodeToString(h[:]), len(b)}
	}
	for _, n := range []int{32, 4096, 32768, 180000} {
		d := descriptor{1, "gear", "sha256", "example", "source", int64(n * 16384), make([]chunk, n)}
		for i := range d.Chunks {
			d.Chunks[i] = pool[i%len(pool)]
		}
		body, e := json.Marshal(d)
		if e != nil {
			panic(e)
		}
		want := sha256.Sum256(body)
		fmt.Printf("body rows=%d bytes=%d digest=%x\n", n, len(body), want)
		for _, step := range []int{4096, 32768} {
			for trial := 0; trial < 4; trial++ {
				for j := 0; j < 4; j++ {
					arm := (trial + j) % 4
					ceiling := []int64{0, 64 << 10, 256 << 10, 1 << 20}[arm]
					r := &http.Response{ContentLength: -1, Body: &fragmented{bytes.NewReader(body), step}}
					runtime.GC()
					var ma, mb runtime.MemStats
					runtime.ReadMemStats(&ma)
					at := time.Now()
					var got []byte
					if arm == 0 {
						got, e = readPeerBody(r, 64<<20)
					} else {
						got, e = readPeerBodyCapped995(r, 64<<20, ceiling)
					}
					wall := time.Since(at)
					runtime.ReadMemStats(&mb)
					if e != nil || !bytes.Equal(got, body) {
						panic("exact healthy body")
					}
					fmt.Printf("row=%d step=%d trial=%d ceiling=%d bytes=%d wall_ns=%d alloc=%d mallocs=%d returned_cap=%d\n", n, step, trial, ceiling, len(body), wall.Nanoseconds(), mb.TotalAlloc-ma.TotalAlloc, mb.Mallocs-ma.Mallocs, cap(got))
				}
			}
		}
		// Declared content length path: exact same direct buffer, no cap restriction.
		r := &http.Response{ContentLength: int64(len(body)), Body: &fragmented{bytes.NewReader(body), 4096}}
		got, e := readPeerBodyCapped995(r, 64<<20, 256<<10)
		if e != nil || !bytes.Equal(got, body) {
			panic("known-length")
		}
	}
}
