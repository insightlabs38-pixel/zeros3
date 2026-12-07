package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

func scanLocalFileStock321(path string) (chunks []syncLocalChunk, total int64, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	c := newCDCChunker(f)
	var offset int64
	for {
		chunk, err := c.next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, err
		}
		sum := sha256.Sum256(chunk)
		chunks = append(chunks, syncLocalChunk{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk)), Offset: offset})
		offset += int64(len(chunk))
	}
	return chunks, offset, nil
}
