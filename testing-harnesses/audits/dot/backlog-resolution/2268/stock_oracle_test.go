package main

import (
	"bytes"
	"context"
	"crypto/sha256"
)

func (c *ociClient) inflateZstdStock2268(ctx context.Context, f *ociFile, compressed, diff [32]byte) (*ociFile, error) {
	const most = 256 << 20
	if f.size < 0 || f.size > most {
		return nil, errRepLimit
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	raw, err := c.all(ctx, f, most)
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) != f.size || sha256.Sum256(raw) != compressed {
		return nil, errRepMismatch
	}
	lim := repZSDefaultLimits()
	lim.MaxFrameDecoded, lim.MaxTotalDecoded, lim.MaxIRBytes = most, most, most
	var out bytes.Buffer
	x, err := repZSParse(&zstdProjectionReader{ctx: ctx, input: bytes.NewReader(raw)}, &out, nil, repZSOptions{repZSLimits: lim})
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	if x.Stats.TotalBytes != int64(len(raw)) || x.Stats.PlainBytes != int64(out.Len()) || sha256.Sum256(out.Bytes()) != diff {
		return nil, errRepMismatch
	}
	return &ociFile{path: f.path, how: ociInline, size: int64(out.Len()), data: out.Bytes()}, nil
}
