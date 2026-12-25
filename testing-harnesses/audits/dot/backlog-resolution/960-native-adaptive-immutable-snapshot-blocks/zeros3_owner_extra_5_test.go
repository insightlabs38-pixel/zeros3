package main

import (
	"bytes"
	"crypto/sha256"
)

// Exact owner source helper e82db10dbb119169462438b3bfbfb34e5cf8157e.
func g1Pin(s *Store, data []byte) ([32]byte, error) {
	sha := sha256.Sum256(data)
	if rec, err := s.authLoad(sha); err != nil || rec != nil {
		return sha, err
	}
	pieces, err := chunkData(bytes.NewReader(data))
	if err != nil {
		return sha, err
	}
	b := s.newCASBatch()
	defer b.Abort()
	ps := make([]authPiece, len(pieces))
	for i, p := range pieces {
		if _, err := b.Add(p.data); err != nil {
			return sha, err
		}
		ps[i] = authPiece{p.sha, int64(len(p.data))}
	}
	if err := b.Flush(); err != nil {
		return sha, err
	}
	return sha, s.authPublish(&authRecord{SHA: sha, Size: int64(len(data)), Gen: 1, Form: authFormPin, Pieces: ps})
}
