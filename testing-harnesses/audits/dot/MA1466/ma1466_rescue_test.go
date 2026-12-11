package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"slices"
)

type ma1466Payload struct {
	size          int
	plain, preset []byte
	codec         byte
}

// Test-only writer for ordinary exact packs. Reuse actual encoded
// payloads rather than materializing a second staged file in this arm.
func ma1466LiteralRescue(s *Store, rows []compactCandidate, read func([32]byte) ([]byte, error), prefix []byte) (string, []packEntry, string, int64, int64, int, error) {
	c := newBlockCompressor(true, 0)
	inc := chooseSmallRecordContext(rows, read, c)
	var candidate *packDict
	var copyDict []byte
	route := "no-context"
	if inc != nil {
		candidate = inc
		copyDict = append([]byte(packDictCopyMagic), inc.data...)
		route = "stock"
	} else if len(rows) <= 128 && len(prefix) > 0 && len(prefix) <= 1024 {
		copyDict = append([]byte(packDictCopyMagic), prefix...)
		d := &packDict{sha: sha256.Sum256(prefix), copySHA: sha256.Sum256(copyDict), data: prefix}
		if !slices.ContainsFunc(rows, func(c compactCandidate) bool { return c.sum == d.sha || c.sum == d.copySHA }) {
			candidate = d
		}
	}
	b, e := s.newPackBuilder(tierHot, nil, len(rows)+2)
	if e != nil {
		return "", nil, route, 0, 0, 0, e
	}
	fully := false
	defer func() {
		if !fully {
			b.Abort()
		}
	}()
	per := packRecHdr(b.v2) + packIndexEntrySize
	predicted := packFixedBytes + int64(len(rows))*per
	gross, net := int64(0), int64(0)
	held := 0
	planned := make([]ma1466Payload, len(rows))
	if route == "stock" || candidate == nil {
		if candidate != nil {
			c.blk, c.preset = candidate, true
			predicted += int64(len(candidate.data)+len(copyDict)) + 2*per
			b.addEncoded(candidate.sha, len(candidate.data), candidate.data, packCodecPresetDict)
		}
		for _, x := range rows {
			d, e := read(x.sum)
			if e != nil {
				return "", nil, route, 0, 0, 0, e
			}
			p, k := c.encode(d)
			predicted += int64(len(p))
			b.addEncoded(x.sum, len(d), p, k)
		}
		if candidate != nil {
			b.addEncoded(candidate.copySHA, len(copyDict), copyDict, packCodecPresetDict)
		}
		path, es, e := b.Finish()
		fully = e == nil
		return path, es, route, predicted, 0, 0, e
	}
	c.blk = candidate
	for i, x := range rows {
		if x.size > packPresetMaxRecord {
			continue
		}
		d, e := read(x.sum)
		if e != nil {
			return "", nil, route, 0, 0, held, e
		}
		if len(d) != int(x.size) {
			return "", nil, route, 0, 0, held, fmt.Errorf("verified input changed length")
		}
		p, k := c.encodeIndependent(d)
		if k != packCodecRaw {
			p = bytes.Clone(p)
			held += len(p)
		}
		planned[i] = ma1466Payload{size: len(d), plain: p, codec: k}
		if q := c.encodePreset(d, len(p)); q != nil {
			planned[i].preset = bytes.Clone(q)
			held += len(q)
			gross += int64(len(p) - len(q))
		}
	}
	overhead := int64(len(candidate.data)+len(copyDict)) + 2*per
	net = gross - overhead
	use := net >= 4096
	if use {
		route = "literal"
		predicted += overhead
		b.addEncoded(candidate.sha, len(candidate.data), candidate.data, packCodecPresetDict)
	}
	for i, x := range rows {
		v := planned[i]
		if v.plain == nil {
			d, e := read(x.sum)
			if e != nil {
				return "", nil, route, 0, 0, held, e
			}
			v.size = len(d)
			v.plain, v.codec = c.encodeIndependent(d)
		}
		if use && v.preset != nil {
			v.plain, v.codec = v.preset, packCodecPreset
		}
		predicted += int64(len(v.plain))
		b.addEncoded(x.sum, v.size, v.plain, v.codec)
	}
	if use {
		b.addEncoded(candidate.copySHA, len(copyDict), copyDict, packCodecPresetDict)
	}
	path, es, e := b.Finish()
	fully = e == nil
	return path, es, route, predicted, net, held, e
}
