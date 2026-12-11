from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) assembleMultipart(')
b=s.index('// buildManifestV1FromRefs',a)
d=s[a:b]
tail='\temit := func(sum [32]byte, chunk []byte, known bool) error {'
assert d.count(tail)==1
d=d.replace(tail,'''	var digestText strings.Builder
	addRef := func(sum [32]byte, n int64) {
		if !ma1633Experiment || total < 4<<20 {
			res.chunks = append(res.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length:n})
			return
		}
		const width = 2*sha256.Size
		if digestText.Cap()-digestText.Len() < width {
			digestText.Reset()
			digestText.Grow(128*width)
		}
		var h [width]byte
		hex.Encode(h[:], sum[:])
		off := digestText.Len()
		digestText.Write(h[:])
		res.chunks = append(res.chunks, chunkRef{SHA256:digestText.String()[off:], Length:n})
	}
'''+tail)
for old,new in [
 ('res.chunks = append(res.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk))})','addRef(sum, int64(len(chunk)))'),
 ('res.chunks = append(res.chunks, chunkRef{SHA256: hex.EncodeToString(p.sum[:]), Length: p.n})','addRef(p.sum,p.n)'),
]:
 assert d.count(old)==1
 d=d.replace(old,new)
s=s[:a]+'var ma1633Experiment bool\n\n'+d+s[b:]
p.write_text(s)
