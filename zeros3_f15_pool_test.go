package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand"
	"sync"
	"testing"
)

// TestF15DictWindowPool: LZRC blocks decoded through a dictionary's window pool
// equal the copy path, concurrent decodes of one cached dictionary
// agree, and a malformed block leaves the pooled dictionary prefix intact.
func TestF15DictWindowPool(t *testing.T) {
	rng := rand.New(rand.NewSource(15))
	words := make([]string, 400)
	for i := range words {
		words[i] = fmt.Sprintf("w%04x", rng.Intn(1<<16))
	}
	text := func(n int) []byte {
		var b bytes.Buffer
		for b.Len() < n {
			b.WriteString(words[rng.Intn(len(words))])
			b.WriteByte(' ')
		}
		return b.Bytes()[:n]
	}
	dictData := text(16 << 10)
	stream, ok := newLZRCEncoder().encodeBlock(nil, dictData, len(dictData)-1)
	if !ok {
		t.Fatal("dictionary does not shrink")
	}
	r, err := decodeNativeDict(stream, uint32(len(dictData)), sha256.Sum256(dictData))
	if err != nil {
		t.Fatal(err)
	}
	pooled := r.value
	if pooled.wins == nil {
		t.Fatal("a decoded LZRC dictionary has no window pool")
	}
	plain := packDictValue{data: pooled.data, model: pooled.model}
	e := newLZRCEncoder()
	e.setDict(pooled.data, pooled.model)
	var blocks, encs [][]byte
	for _, n := range []int{1 << nativeBlockLog, 777, 40000} {
		blk := text(n)
		enc, ok := e.encodeBlock(nil, blk, len(blk)-1)
		if !ok {
			t.Fatalf("block of %d bytes does not shrink", n)
		}
		blocks, encs = append(blocks, blk), append(encs, enc)
	}
	decode := func(d packDictValue, i int, p []byte) ([]byte, error) {
		b := &packBlocks{log: nativeBlockLog, coder: packCoderLZRC, lens: []uint32{uint32(len(p))}, sums: [][32]byte{sha256.Sum256(blocks[i])}}
		dst := make([]byte, len(blocks[i]))
		return dst, b.decodeBlock(0, p, d, dst, true, nil)
	}
	for i := range blocks {
		for _, d := range []packDictValue{plain, pooled, pooled} {
			got, err := decode(d, i, encs[i])
			if err != nil || !bytes.Equal(got, blocks[i]) {
				t.Fatalf("block %d (pool %v): %v", i, d.wins != nil, err)
			}
		}
	}
	bad := bytes.Clone(encs[0])
	for j := 8; j < len(bad); j += 97 {
		bad[j] ^= 0x5a
	}
	if _, err := decode(pooled, 0, bad); err == nil {
		t.Fatal("a damaged block decoded")
	}
	for range 4 {
		wp := pooled.wins.Get().(*[]byte)
		if !bytes.Equal((*wp)[:len(dictData)], dictData) {
			t.Fatal("a pooled window lost its dictionary prefix")
		}
		defer pooled.wins.Put(wp)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for g := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for k := range 30 {
				i := (g + k) % len(blocks)
				p := encs[i]
				if k%7 == 3 {
					p = bad
					i = 0
				}
				got, err := decode(pooled, i, p)
				if p[0] == bad[0] && &p[0] == &bad[0] {
					if err == nil {
						errs <- fmt.Errorf("damaged block decoded")
					}
					continue
				}
				if err != nil || !bytes.Equal(got, blocks[i]) {
					errs <- fmt.Errorf("goroutine %d block %d: %v", g, i, err)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
}
