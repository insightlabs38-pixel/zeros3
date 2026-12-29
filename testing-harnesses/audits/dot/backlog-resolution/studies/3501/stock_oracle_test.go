package main
import("cmp";"context";"encoding/hex";"io";"strings")
func (s *Store) volumeBuildVerityStock3481(ctx context.Context, id string, gen uint64, o VerityOptions) (res VerityBuildResult, err error) {
	r, e := s.VolumeOpenReader(id, gen)
	if e != nil {
		return res, e
	}
	defer r.Close()
	g, e := veritySelection(r.Size(), o)
	if e != nil {
		return res, e
	}
	if g.total > volMaxSize {
		return res, verityBad("native hash volume capacity")
	}
	salt := append([]byte(nil), o.Salt...)
	root := r.Root()
	res.DataVolume, res.DataGeneration, res.DataOffset, res.DataSize, res.HashSize, res.DataBlock, res.HashBlock, res.Salt = root.Volume, root.Gen, o.Offset, g.size, g.total, g.db, g.hb, salt
	var w *VolumeWriter
	if g.total > 0 {
		geo, e := VolumeGeometry{volDefaultBlock, volDefaultFanout}.geo()
		if e != nil {
			return res, e
		}
		w, e = s.volWriter(&VolumeRoot{Volume: newUUIDv7(), Size: g.total, geo: geo}, 0)
		if e != nil {
			return res, e
		}
		defer w.Close()
		release, e := s.ingestSlots.acquireFor(ctx, "verity "+w.vol)
		if e != nil {
			return res, e
		}
		defer release()
	}
	levels := make([]verityLevel, len(g.counts))
	for i := range levels {
		levels[i].buf = make([]byte, g.hb)
	}
	var hashRoot [32]byte
	roots := 0
	var push func(int, [32]byte) error
	var flush func(int) error
	flush = func(i int) error {
		l := &levels[i]
		if l.used == 0 {
			return nil
		}
		if l.written >= g.counts[i] {
			return verityBad("level block count")
		}
		off := g.offsets[i] + l.written*g.hb
		n, e := w.WriteAt(l.buf, off)
		if n != len(l.buf) || e != nil {
			return cmp.Or(e, io.ErrShortWrite)
		}
		sum := verityDigest(salt, l.buf)
		clear(l.buf)
		l.used = 0
		l.written++
		return push(i+1, sum)
	}
	push = func(i int, sum [32]byte) error {
		if i == len(levels) {
			hashRoot = sum
			roots++
			if roots != 1 {
				return verityBad("multiple root digests")
			}
			return nil
		}
		l := &levels[i]
		copy(l.buf[l.used:], sum[:])
		l.used += 32
		if l.used == len(l.buf) {
			return flush(i)
		}
		return nil
	}
	// Aligned bounded source batches; every data block enters exactly once.
	batch := max(g.db, (int64(1)<<20)/g.db*g.db)
	buf := make([]byte, batch)
	for at := int64(0); at < g.size; {
		if e = ctx.Err(); e != nil {
			return res, e
		}
		n := min(batch, g.size-at)
		if e = verityRead(r, buf[:n], o.Offset+at); e != nil {
			return res, e
		}
		for j := int64(0); j < n; j += g.db {
			if e = push(0, verityDigest(salt, buf[j:j+g.db])); e != nil {
				return res, e
			}
		}
		at += n
		res.HashedBytes += n
	}
	for i := range levels {
		if e = flush(i); e != nil {
			return res, e
		}
		if levels[i].written != g.counts[i] {
			return res, verityBad("incomplete hash level")
		}
	}
	if roots != 1 {
		return res, verityBad("missing root")
	}
	res.RootHash = hex.EncodeToString(hashRoot[:])
	if o.ExpectedRoot != "" && res.RootHash != strings.ToLower(o.ExpectedRoot) {
		return res, verityBad("root hash differs")
	}
	if w != nil {
		out, e := w.Commit()
		if e != nil {
			return res, e
		}
		res.HashVolume, res.HashGeneration = out.Volume, out.Gen
	}
	return res, nil
}

