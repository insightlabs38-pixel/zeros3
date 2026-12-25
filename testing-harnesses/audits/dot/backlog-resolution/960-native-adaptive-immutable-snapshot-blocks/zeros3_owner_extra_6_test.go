package main

import (
	"bytes"
	"crypto/sha256"
	"io"
)

// Exact owner declarations source blob 18d0de6c58ca90c70290ce448a88396c1c9fd157.
type chunkPiece struct {
	data []byte
	sha  [32]byte
}

func chunkData(r io.Reader) ([]chunkPiece, error) {
	c := newCDCChunker(r)
	defer c.release()
	var pieces []chunkPiece
	for {
		chunk, err := c.nextView()
		if err == io.EOF {
			return pieces, nil
		}
		if err != nil {
			return nil, err
		}
		pieces = append(pieces, chunkPiece{data: bytes.Clone(chunk), sha: sha256.Sum256(chunk)})
	}
}
