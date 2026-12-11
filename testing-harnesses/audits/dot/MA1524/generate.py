from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go'
s=p.read_text()
a=s.index('// offloadObject uploads one group')
s=s[:a]+'''// offloadPackDigest checks the actual bytes consumed by upload. Checking
// before the last read succeeds prevents a mismatched single PUT or multipart
// completion. The caller still validates the local index and reads back S3.
type offloadPackDigest struct {
	h hash.Hash
	bodyLeft int64
	footer [packFooterSize]byte
	footerAt int
	id string
}

func (d *offloadPackDigest) Write(p []byte) (int, error) {
	n := len(p)
	b := int(min(d.bodyLeft, int64(n)))
	if b != 0 {
		d.h.Write(p[:b])
		d.bodyLeft -= int64(b)
	}
	if d.bodyLeft == 0 && d.footerAt == 0 {
		var digest [32]byte
		if hex.EncodeToString(d.h.Sum(digest[:0])) != d.id {
			return 0, fmt.Errorf("remote: pack %s upload bytes do not hash to its id", d.id)
		}
	}
	tail := p[b:]
	if len(tail) > len(d.footer)-d.footerAt ||
		!bytes.Equal(tail, d.footer[d.footerAt:d.footerAt+len(tail)]) {
		return 0, fmt.Errorf("remote: pack %s footer changed before upload", d.id)
	}
	d.footerAt += len(tail)
	d.h.Write(tail)
	return n, nil
}

'''+s[a:]
a=s.index('\t// The object\'s SHA-256 names a bundle; a single pack keeps its id.')
b=s.index('\tfireTestHook(hookRemoteAfterUpload)',a)
s=s[:a]+'''	h := sha256.New()
	var sum string
	key := "packs/" + g[0].info.id + packFileSuffix
	var packDigest *offloadPackDigest
	uploadReader := io.MultiReader(readers...)
	if len(g) > 1 {
		// A bundle needs its whole-object digest before picking its key.
		if _, err := io.Copy(h, uploadReader); err != nil {
			return size, 0, 0, err
		}
		sum = hex.EncodeToString(h.Sum(nil))
		key = "bundles/" + sum + remoteBundleSuffix
		for _, r := range readers {
			r.(io.Seeker).Seek(0, io.SeekStart)
		}
		uploadReader = io.MultiReader(readers...)
	} else {
		if size < packHeaderSize+packFooterSize {
			return size, 0, 0, fmt.Errorf("remote: pack %s too short to upload", g[0].info.id)
		}
		packDigest = &offloadPackDigest{h: h, bodyLeft: size-packFooterSize, id: g[0].info.id}
		if _, err := files[0].ReadAt(packDigest.footer[:], size-packFooterSize); err != nil {
			return size, 0, 0, err
		}
		uploadReader = io.TeeReader(uploadReader, packDigest)
	}
	fireTestHook(hookRemoteBeforeUpload)
	if err := rs.upload(ctx, key, uploadReader, size); err != nil {
		return size, 0, 0, err
	}
	if packDigest != nil {
		if packDigest.bodyLeft != 0 || packDigest.footerAt != packFooterSize {
			return size, 0, 0, errors.New("remote: incomplete pack digest after upload")
		}
		sum = hex.EncodeToString(h.Sum(nil))
	}
'''+s[b:]
a=s.index('\t\t// The read index comes from the local bytes, which must hash to the pack\'s id.',a)
s=s[:a]+'''		if packDigest != nil {
			var currentFooter [packFooterSize]byte
			if _, err := files[i].ReadAt(currentFooter[:], m.info.size-packFooterSize); err != nil {
				return size, size, stubs, err
			}
			if currentFooter != packDigest.footer {
				return size, size, stubs, fmt.Errorf("remote: pack %s footer changed before stub publication", m.info.id)
			}
		}
'''+s[a:]
p.write_text(s)
