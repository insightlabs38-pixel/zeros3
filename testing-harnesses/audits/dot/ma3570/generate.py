from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
k='type assemblePiece struct {\n'
assert s.count(k)==1
s=s.replace(k,k+'\tcanonical string\n',1)
i=s.index('func (s *Store) assembleMultipart(')
j=s.index('// buildManifestV1FromRefs',i)
v=s[i:j]
def rep(old,new):
    global v
    assert v.count(old)==1,old
    v=v.replace(old,new)
rep('p.sum, p.n, p.part = sum, ref.Length, parts[pi].partNumber','''p.sum, p.n, p.part = sum, ref.Length, parts[pi].partNumber
		p.canonical = ""
		if ma3570ReuseText && !strings.ContainsAny(ref.SHA256, "ABCDEF") {
			p.canonical = ref.SHA256
		}''')
rep('emit := func(sum [32]byte, chunk []byte, known bool) error {','emit := func(sum [32]byte, chunk []byte, known bool, canonical string) error {')
rep('res.chunks = append(res.chunks, chunkRef{SHA256: hex.EncodeToString(sum[:]), Length: int64(len(chunk))})','''if !known || canonical == "" {
			canonical = hex.EncodeToString(sum[:])
		}
		res.chunks = append(res.chunks, chunkRef{SHA256: canonical, Length: int64(len(chunk))})''')
rep('var wholeSum [32]byte','var wholeSum [32]byte\n\tvar wholeText string')
rep('res.chunks = append(res.chunks, chunkRef{SHA256: hex.EncodeToString(p.sum[:]), Length: p.n})','''canonical := p.canonical
			if canonical == "" {canonical = hex.EncodeToString(p.sum[:])}
			res.chunks = append(res.chunks, chunkRef{SHA256: canonical, Length: p.n})''')
rep('emit(p.sum, data, true)','emit(p.sum, data, true, p.canonical)')
rep('wholeSum, wholeLen, whole = p.sum, len(data), &wholeSum','wholeSum, wholeLen, whole, wholeText = p.sum, len(data), &wholeSum, p.canonical')
rep('emit(wholeSum, d[:n], known)','emit(wholeSum, d[:n], known, wholeText)')
rep('emit(wholeSum, buf[start:end], known)','emit(wholeSum, buf[start:end], known, wholeText)')
b.write_text(s[:i]+'var ma3570ReuseText bool\n\n'+v+s[j:])
