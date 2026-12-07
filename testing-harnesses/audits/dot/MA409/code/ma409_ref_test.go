package main

import (
	"fmt"
)

func (g *rgGraph) ma409Original(nd *rgNode) error {
	if nd.canon == nil || nd.canon.File == nil {
		return fmt.Errorf("optimize: stream %x has no planning source", nd.sha[:6])
	}
	b := g.s.newCASBatch()
	defer b.Abort()
	var off int64
	for _, c := range nd.obj.man.Chunks {
		sum, _ := decodeHexSHA256(c.SHA256)
		if n, err := g.s.casStat(sum); err != nil || n != c.Length {
			data := make([]byte, c.Length)
			if _, err := nd.canon.File.ReadAt(data, off); err != nil {
				return err
			}
			got, err := b.Add(data)
			if err != nil {
				return err
			}
			if got != sum {
				return fmt.Errorf("%w: canonical chunk at %d", errAuthMismatch, off)
			}
		}
		off += c.Length
	}
	if err := b.Flush(); err != nil {
		return err
	}
	g.canonSt.Materialized++
	return nil
}
