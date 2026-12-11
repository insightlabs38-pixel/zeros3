from pathlib import Path
p=Path(__file__).resolve().parent/'src'/'zeros3.go';s=p.read_text()
a=s.index('func multipartETag(')
b=s.index('// multipartReader presents',a)
f=s[a:b]
f='var ma1600Mode int\n'+f
x='''	for _, p := range parts {
		raw, err := hex.DecodeString(p.etag)'''
assert f.count(x)==1
f=f.replace(x,'''	var fixed [md5.Size]byte
	for _, p := range parts {
		if ma1600Mode&1!=0 {
			if len(p.etag)!=2*md5.Size {return "",fmt.Errorf("multipart: part %d has a malformed stored etag",p.partNumber)}
			if _,err:=hex.Decode(fixed[:],[]byte(p.etag));err!=nil{return "",fmt.Errorf("multipart: part %d has a malformed stored etag",p.partNumber)}
			h.Write(fixed[:])
			continue
		}
		raw, err := hex.DecodeString(p.etag)''')
s=s[:a]+f+s[b:]
a=s.index('func (s *Store) provenMultipart(')
b=s.index('// commitPart records',a)
f=s[a:b]
x='''	var prior string
	for i, part := range parts {'''
assert f.count(x)==1
f=f.replace(x,'''	var prior string
	var refs int
	for i, part := range parts {
		if ma1600Mode&2!=0 {
			refs+=min(len(part.chunks),(1<<20)-refs)
		}''')
x='''	res := ingestResult{chunks: []chunkRef{}, objSHA256: sum}'''
assert f.count(x)==1
f=f.replace(x,'''	res := ingestResult{chunks:make([]chunkRef,0,refs),objSHA256:sum}''')
p.write_text(s[:a]+f+s[b:])
