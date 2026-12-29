package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"strings"
)

func (s *Store) VolumeImportAndroidSparseStock3676(ctx context.Context, id string, gen uint64, offset, length int64, g VolumeGeometry, expectedSHA256 string) (res AndroidSparseImportResult, err error) {
	if ctx == nil {
		return res, androidSparseBad("nil context")
	}
	if e := ctx.Err(); e != nil {
		return res, e
	}
	if expectedSHA256 != "" {
		if _, e := decodeHexSHA256(expectedSHA256); e != nil {
			return res, e
		}
	}
	defer s.beginOp()()
	r, e := s.VolumeOpenReader(id, gen)
	if e != nil {
		return res, e
	}
	defer r.Close()
	v, e := OpenAndroidSparse(androidSparseCtxReader{ctx, r}, r.Size(), offset, length)
	if e != nil {
		return res, e
	}
	source := r.root
	if v.logical == 0 {
		return res, androidSparseBad("empty image cannot be an ordinary volume")
	}
	res.SourceVolume, res.SourceGeneration, res.LogicalBytes, res.FullCRC = source.Volume, source.Gen, v.logical, v.fullCRC
	w, e := s.volumeCreateWriter(v.logical, g)
	if e != nil {
		return res, e
	}
	defer w.Close()
	release, e := s.ingestSlots.acquireFor(ctx, "Android sparse volume "+w.vol)
	if e != nil {
		return res, e
	}
	defer release()
	x := s.rootSources()
	defer x.held.close()
	in, e := x.open(ComposeSource{Volume: source.Volume, Generation: source.Gen})
	if e != nil {
		return res, e
	}
	var buf []byte
	for _, span := range v.spans {
		if e = ctx.Err(); e != nil {
			return res, e
		}
		n := span.end - span.start
		switch span.kind {
		case 0xcac1:
			for at := int64(0); at < n; {
				if e = ctx.Err(); e != nil {
					return res, e
				}
				k := min(int64(64<<20), n-at)
				if e = w.compose(x, span.start+at, in, v.offset+span.physical+at, k); e != nil {
					return res, e
				}
				at += k
			}
			res.RawBytes += n
		case 0xcac2:
			if span.fill == ([4]byte{}) {
				res.ZeroBytes += n
				continue
			}
			if buf == nil {
				buf = make([]byte, 1<<20)
			}
			copy(buf, span.fill[:])
			for k := 4; k < len(buf); {
				k += copy(buf[k:], buf[:k])
			}
			for off := span.start; off < span.end; {
				if e = ctx.Err(); e != nil {
					return res, e
				}
				k := min(int64(len(buf)), span.end-off)
				m, e := w.WriteAt(buf[:k], off)
				if e != nil {
					return res, e
				}
				if int64(m) != k {
					return res, io.ErrShortWrite
				}
				off += k
			}
			res.FillBytes += n
		case 0xcac3:
			res.ZeroBytes += n
		}
	}
	res.NamedBytes, res.CopiedBytes = x.named, x.copied
	if expectedSHA256 != "" {
		z := sha256.New()
		if buf == nil {
			buf = make([]byte, 1<<20)
		}
		for off := int64(0); off < v.logical; {
			if e = ctx.Err(); e != nil {
				return res, e
			}
			n := min(int64(len(buf)), v.logical-off)
			m, e := w.ReadAt(buf[:n], off)
			if e != nil && e != io.EOF {
				return res, e
			}
			if int64(m) != n {
				return res, io.ErrUnexpectedEOF
			}
			z.Write(buf[:n])
			off += n
		}
		res.SHA256 = hex.EncodeToString(z.Sum(nil))
		if res.SHA256 != strings.ToLower(expectedSHA256) {
			return res, androidSparseBad("expanded SHA256 mismatch")
		}
	}
	if e = ctx.Err(); e != nil {
		return res, e
	}
	out, e := w.Commit()
	if e != nil {
		return res, e
	}
	res.Volume, res.Generation = out.Volume, out.Gen
	return res, nil
}
