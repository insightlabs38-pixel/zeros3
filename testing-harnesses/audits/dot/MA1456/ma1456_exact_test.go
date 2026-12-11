package main

import (
	"bytes"
	"crypto/sha256"
	"slices"
)

type ma1456Payload struct {
	plain          int
	normal, preset []byte
	codec          byte
}

func ma1456ExactFallback(s *Store, batch []compactCandidate, read func([32]byte) ([]byte, error)) (string, []packEntry, int64, int64, int, error) {
	c := newBlockCompressor(true, 0)
	var tape []byte
	ma1456CaptureContext = func(b []byte) { tape = b }
	ctx := chooseSmallRecordContext(batch, read, c)
	ma1456CaptureContext = nil
	already := ctx != nil
	var copyOfDict []byte
	var net int64
	var held int
	// Experimental bound: at most 128 immutable small records. Spool each
	// selected payload once and stream large or approved-stock packs normally.
	if ctx == nil && len(tape) > 0 && len(batch) <= 128 {
		ok := true
		for _, x := range batch {
			if x.size <= 0 || x.size > 4096 {
				ok = false
				break
			}
		}
		if ok {
			pad := tape[len(tape)-min(4096, len(tape)):]
			ext := append([]byte(packDictCopyMagic), pad...)
			d := &packDict{sha: sha256.Sum256(pad), copySHA: sha256.Sum256(ext), data: pad}
			if !slices.ContainsFunc(batch, func(x compactCandidate) bool { return x.sum == d.sha || x.sum == d.copySHA }) {
				ctx = d
				copyOfDict = ext
			}
		}
	}
	b, err := s.newPackBuilder(tierHot, nil, len(batch)+2)
	if err != nil {
		return "", nil, 0, 0, 0, err
	}
	committed := false
	defer func() {
		if !committed {
			b.Abort()
		}
	}()
	if ctx == nil || already {
		if ctx != nil {
			copyOfDict = append([]byte(packDictCopyMagic), ctx.data...)
			c.blk, c.preset = ctx, true
			b.addEncoded(ctx.sha, len(ctx.data), ctx.data, packCodecPresetDict)
		}
		for _, x := range batch {
			d, e := read(x.sum)
			if e != nil {
				return "", nil, 0, 0, 0, e
			}
			p, codec := c.encode(d)
			b.addEncoded(x.sum, len(d), p, codec)
		}
		if ctx != nil {
			b.addEncoded(ctx.copySHA, len(copyOfDict), copyOfDict, packCodecPresetDict)
		}
		p, es, e := b.Finish()
		committed = e == nil
		return p, es, 0, 0, 0, e
	}
	c.blk = ctx
	payloads := make([]ma1456Payload, 0, len(batch))
	perRecord := packRecHdr(b.v2) + packIndexEntrySize
	raw := packFixedBytes + int64(len(batch))*perRecord
	gross := int64(0)
	for _, x := range batch {
		d, e := read(x.sum)
		if e != nil {
			return "", nil, 0, 0, 0, e
		}
		p, codec := c.encodeIndependent(d)
		if codec != packCodecRaw {
			p = bytes.Clone(p)
			held += len(p)
		}
		item := ma1456Payload{plain: len(d), normal: p, codec: codec}
		if v := c.encodePreset(d, len(p)); v != nil {
			item.preset = bytes.Clone(v)
			held += len(v)
			gross += int64(len(p) - len(v))
		}
		raw += int64(len(p))
		payloads = append(payloads, item)
	}
	overhead := int64(len(ctx.data)+len(copyOfDict)) + 2*perRecord
	net = gross - overhead
	// Exact net pack-file byte check. Give up a potentially smaller
	// marginal win to ask for at least one 4 KiB file-length reduction here.
	use := net >= 4096
	predict := raw
	if use {
		b.addEncoded(ctx.sha, len(ctx.data), ctx.data, packCodecPresetDict)
		predict -= net
	}
	for i, v := range payloads {
		if use && v.preset != nil {
			b.addEncoded(batch[i].sum, v.plain, v.preset, packCodecPreset)
		} else {
			b.addEncoded(batch[i].sum, v.plain, v.normal, v.codec)
		}
	}
	if use {
		b.addEncoded(ctx.copySHA, len(copyOfDict), copyOfDict, packCodecPresetDict)
	}
	p, es, e := b.Finish()
	committed = e == nil
	return p, es, predict, net, held, e
}
