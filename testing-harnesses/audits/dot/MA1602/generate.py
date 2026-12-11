from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go';s=p.read_text()
a=s.index('func multipartETag(')
b=s.index('// multipartReader presents',a)
t=s[a:b]
x='''	for _, p := range parts {
		raw, err := hex.DecodeString(p.etag)
		if err != nil || len(raw) != md5.Size {
			return "", fmt.Errorf("multipart: part %d has a malformed stored etag", p.partNumber)
		}
		h.Write(raw)
	}'''
y='''	var raw [md5.Size]byte
	for _, p := range parts {
		if len(p.etag) != 2*md5.Size {
			return "", fmt.Errorf("multipart: part %d has a malformed stored etag", p.partNumber)
		}
		if _, err := hex.Decode(raw[:], []byte(p.etag)); err != nil {
			return "", fmt.Errorf("multipart: part %d has a malformed stored etag", p.partNumber)
		}
		h.Write(raw[:])
	}'''
assert t.count(x)==1
s=s[:a]+t.replace(x,y)+s[b:]
a=s.index('func (s *Store) provenMultipart(')
b=s.index('// commitPart records',a)
t=s[a:b]
x='''	res := ingestResult{chunks: []chunkRef{}, objSHA256: sum}'''
assert t.count(x)==1
t=t.replace(x,'''	res := ingestResult{objSHA256: sum}
	var refs int''')
x='''		res.chunks = append(res.chunks, part.chunks...)
		res.size += length
	}
	return res, true'''
y='''		refs += min(len(part.chunks), (1<<16)-refs)
		res.size += length
	}
	// All parts have passed proof, length and local presence checks.
	// Reserve the common case once; larger completions grow normally.
	res.chunks = make([]chunkRef, 0, refs)
	for _, part := range parts {
		res.chunks = append(res.chunks, part.chunks...)
	}
	return res, true'''
assert t.count(x)==1
p.write_text(s[:a]+t.replace(x,y)+s[b:])
