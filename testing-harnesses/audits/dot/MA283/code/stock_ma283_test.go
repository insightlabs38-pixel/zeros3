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

type ma283StockTailWriter struct {
	h    hash.Hash
	tail []byte
	max  int
}

func (w *ma283StockTailWriter) Write(p []byte) (int, error) {
	w.h.Write(p)
	w.tail = append(w.tail, p...)
	if len(w.tail) > 2*w.max {
		w.tail = append(w.tail[:0], w.tail[len(w.tail)-w.max:]...)
	}
	return len(p), nil
}

func ma283StockVerifyRemoteObject(ctx context.Context, rs *remoteStore, key string, o *imageObject) error {
	var w *ma283StockTailWriter
	err := rs.stream(ctx, key, o.entry.Size, func() io.Writer { w = &ma283StockTailWriter{h: sha256.New(), max: 1 << 20}; return w })
	if err != nil {
		return fmt.Errorf("remote object %s: %w", key, err)
	}
	if !bytes.Equal(w.h.Sum(nil), o.entry.SHA256[:]) {
		return fmt.Errorf("remote object %s has a different SHA-256 than its sidecars record", key)
	}
	if o.entry.Kind != 2 {
		return nil
	}
	t := w.tail[max(0, len(w.tail)-w.max):]
	if len(t) < 16 || string(t[len(t)-8:]) != remoteBundleMagic {
		return fmt.Errorf("remote bundle %s has no trailer", key)
	}
	n := binary.LittleEndian.Uint64(t[len(t)-16 : len(t)-8])
	if n > uint64(len(t)-16) {
		return fmt.Errorf("remote bundle %s: trailer exceeds the bytes read", key)
	}
	var tr remoteBundleTrailer
	if err := json.Unmarshal(t[len(t)-16-int(n):len(t)-16], &tr); err != nil {
		return fmt.Errorf("remote bundle %s: trailer: %w", key, err)
	}
	for _, m := range o.members {
		if !slices.Contains(tr.Members, m) {
			return fmt.Errorf("remote bundle %s does not hold pack %s at %d+%d", key, m.ID, m.Offset, m.Size)
		}
	}
	return nil
}
