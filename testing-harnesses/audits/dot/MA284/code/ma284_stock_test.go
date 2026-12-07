package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"slices"
)

func ma284StockVerifyRemoteObject(ctx context.Context, rs *remoteStore, key string, o *imageObject) error {
	var h hash.Hash
	var w *remoteBundleTail283
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer {
		h = sha256.New()
		if o.entry.Kind != 2 {
			return h
		}
		w = &remoteBundleTail283{h: h, buf: make([]byte, int(max(0, min(o.entry.Size, 1<<20))))}
		return w
	})
	if err != nil {
		return fmt.Errorf("remote object %s: %w", key, err)
	}
	if !bytes.Equal(h.Sum(nil), o.entry.SHA256[:]) {
		return fmt.Errorf("remote object %s has a different SHA-256 than its sidecars record", key)
	}
	if o.entry.Kind != 2 {
		return nil
	}
	if w.filled < 16 {
		return fmt.Errorf("remote bundle %s has no trailer", key)
	}
	t := w.suffix(16)
	if string(t[8:]) != remoteBundleMagic {
		return fmt.Errorf("remote bundle %s has no trailer", key)
	}
	n := binary.LittleEndian.Uint64(t[:8])
	if n > uint64(w.filled-16) {
		return fmt.Errorf("remote bundle %s: trailer exceeds the bytes read", key)
	}
	var tr remoteBundleTrailer
	t = w.suffix(16 + int(n))
	if err := json.Unmarshal(t[:int(n)], &tr); err != nil {
		return fmt.Errorf("remote bundle %s: trailer: %w", key, err)
	}
	for _, m := range o.members {
		if !slices.Contains(tr.Members, m) {
			return fmt.Errorf("remote bundle %s does not hold pack %s at %d+%d", key, m.ID, m.Offset, m.Size)
		}
	}
	return nil
}
