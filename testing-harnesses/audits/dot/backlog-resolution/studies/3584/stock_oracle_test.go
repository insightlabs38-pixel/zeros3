package main
import("context";"encoding/hex";"strings";"io";"cmp";"crypto/sha256";"slices")
func (s *Store) fileTreeBuildFSVerityStock3554(ctx context.Context, id string, gen uint64, path string, o FSVerityOptions) (res FSVerityResult, err error) {
	if len(o.Salt) > 32 {
		return res, fsVerityBad("salt length")
	}
	r, e := s.FileTreeOpenReader(id, gen)
	if e != nil {
		return res, e
	}
	defer r.Close()
	f, e := r.Open(path)
	if e != nil {
		return res, e
	}
	g, e := fsVerityGeometryFor(f.Info.Size, o.BlockSize, o.Algorithm)
	if e != nil {
		return res, e
	}
	if g.total > volMaxSize {
		return res, fsVerityBad("hash volume capacity")
	}
	src := r.Root()
	res.Tree, res.Generation, res.Path, res.Commitment, res.Size, res.BlockSize, res.HashSize, res.Algorithm = src.Tree, src.Gen, path, hex.EncodeToString(src.commit[:]), g.size, g.block, g.total, g.name()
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
		release, e := s.ingestSlots.acquireFor(ctx, "fs-verity "+w.vol)
		if e != nil {
			return res, e
		}
		defer release()
	}
	write := func(p []byte, off int64) error {
		if w == nil {
			return fsVerityBad("unexpected tree block")
		}
		n, e := w.WriteAt(p, off)
		if n != len(p) {
			return cmp.Or(e, io.ErrShortWrite)
		}
		return e
	}
	salt := slices.Clone(o.Salt)
	root, flat, e := fsVerityBuildStock3554(ctx, f, g, salt, write)
	if e != nil {
		return res, e
	}
	res.Descriptor = g.descriptor(root, salt)
	sum := fsVeritySum(g.hash(), nil, res.Descriptor[:])
	res.Digest, res.SHA256 = hex.EncodeToString(sum[:g.digest]), hex.EncodeToString(flat[:])
	if o.ExpectedDigest != "" && res.Digest != strings.ToLower(o.ExpectedDigest) {
		return res, fsVerityBad("expected descriptor digest differs")
	}
	if w != nil {
		v, e := w.Commit()
		if e != nil {
			return res, e
		}
		res.HashVolume, res.HashGeneration = v.Volume, v.Gen
	}
	return res, nil
}
func fsVerityBuildStock3554(ctx context.Context, r io.ReaderAt, g fsVerityGeometry, salt []byte, write func([]byte, int64) error) (root [64]byte, flat [32]byte, err error) {
	padded := g.paddedSalt(salt)
	h := g.hash()
	fh := sha256.New()
	levels := make([]fsVerityLevel, len(g.counts))
	for i := range levels {
		levels[i].buf = make([]byte, g.block)
	}
	roots := 0
	var push func(int, [64]byte) error
	var flush func(int) error
	flush = func(i int) error {
		l := &levels[i]
		if l.used == 0 {
			return nil
		}
		if l.written >= g.counts[i] {
			return fsVerityBad("tree level overflow")
		}
		if e := write(l.buf, g.offsets[i]+l.written*g.block); e != nil {
			return e
		}
		sum := fsVeritySum(h, padded, l.buf)
		clear(l.buf)
		l.used = 0
		l.written++
		return push(i+1, sum)
	}
	push = func(i int, sum [64]byte) error {
		if i == len(levels) {
			root = sum
			roots++
			if roots != 1 {
				return fsVerityBad("multiple root digests")
			}
			return nil
		}
		l := &levels[i]
		copy(l.buf[l.used:], sum[:g.digest])
		l.used += g.digest
		if l.used == g.block {
			return flush(i)
		}
		return nil
	}
	batch := max(g.block, (int64(1)<<20)/g.block*g.block)
	buf := make([]byte, batch)
	for at := int64(0); at < g.size; {
		if e := ctx.Err(); e != nil {
			return root, flat, e
		}
		n := min(batch, g.size-at)
		if e := fsVerityRead(r, buf[:n], at); e != nil {
			return root, flat, e
		}
		fh.Write(buf[:n])
		rounded := (n + g.block - 1) / g.block * g.block
		clear(buf[n:rounded])
		for i := int64(0); i < rounded; i += g.block {
			if e := push(0, fsVeritySum(h, padded, buf[i:i+g.block])); e != nil {
				return root, flat, e
			}
		}
		at += n
	}
	for i := range levels {
		if e := flush(i); e != nil {
			return root, flat, e
		}
		if levels[i].written != g.counts[i] {
			return root, flat, fsVerityBad("incomplete level")
		}
	}
	if g.size > 0 && roots != 1 {
		return root, flat, fsVerityBad("missing root")
	}
	fh.Sum(flat[:0])
	return root, flat, nil
}

