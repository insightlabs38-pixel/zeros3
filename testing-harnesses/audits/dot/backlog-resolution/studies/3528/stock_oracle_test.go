package main
import("context";"encoding/hex";"strings";"io";"cmp";"slices")
func (s *Store) fileTreeBuildFSVerityStock3528(ctx context.Context, id string, gen uint64, path string, o FSVerityOptions) (res FSVerityResult, err error) {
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
	root, flat, e := fsVerityBuild(ctx, f, g, salt, write)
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
