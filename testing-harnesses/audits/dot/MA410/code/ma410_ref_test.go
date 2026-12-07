package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
)

func (g *rgGraph) ma410Original(nd, wrap *rgNode, c *repCanon) error {
	man := manifestV1{ManifestUUID: canonUUIDPrefix + hex.EncodeToString(c.SHA[:8]), ObjectSHA256: hex.EncodeToString(c.SHA[:]),
		TotalLength: c.Size, CreatedAt: wrap.obj.t}
	h := sha256.New()
	ch := newCDCChunker(io.NewSectionReader(c.File, 0, c.Size))
	for {
		chunk, err := ch.nextView()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		h.Write(chunk)
		sum := sha256.Sum256(chunk)
		man.Chunks = append(man.Chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk))})
		if _, ok := g.cid[sum]; ok {
			continue
		}
		phys := authStagedChunkPrice(chunk, g.pol.PriceCurrentStorage)
		if n, err := g.s.casStat(sum); err == nil && n == int64(len(chunk)) {
			phys = g.s.physChunk(sum, n, map[[32]byte]int64{}, g.pol.PriceCurrentStorage)
		}
		g.comp(sum, int64(len(chunk)), phys)
	}
	if [32]byte(h.Sum(nil)) != c.SHA {
		return fmt.Errorf("%w: canonical stream %x changed while planning", errAuthMismatch, c.SHA[:6])
	}
	nd.obj = &authObj{sha: c.SHA, man: man, bucket: wrap.obj.bucket, key: wrap.obj.key + "#canon", t: wrap.obj.t}
	nd.canon = c
	g.s.canon.set(c.SHA, c.File)
	g.canonSt.Streams++
	g.canonSt.PlainBytes += c.Size
	g.canonSt.TempPeak += c.Size
	o, err := g.cdcOpt(nd, nil, nil)
	if err != nil {
		return err
	}
	if nd.cur == nil {
		nd.opts, nd.curOpt = []*rgOpt{o}, 0
	} else {
		nd.opts = append(nd.opts, o)
	}
	return nil
}
