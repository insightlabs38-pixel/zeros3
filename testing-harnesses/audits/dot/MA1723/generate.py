from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'lr564/generate.py',str(p)],check=True)
s=p.read_text()
o='	return st.decodeSpan(sum, loc, b, off, end, rd, t0, tr)'
assert s.count(o)==1
s=s.replace(o,'''	if ma1723ReuseHead && w==nil {
		rd=ma1723PrefixReader{rd,head,int64(loc.off)-int64(rh)}
	}
'''+o)
o='// packReader reads a pack file'
assert s.count(o)==1
s=s.replace(o,'''var ma1723ReuseHead bool
type ma1723PrefixReader struct{
	parent io.ReaderAt
	data []byte
	off int64
}
func (r ma1723PrefixReader) ReadAt(dst []byte,off int64)(int,error){
	j:=off-r.off
	if j<0||j>=int64(len(r.data)){return r.parent.ReadAt(dst,off)}
	n:=copy(dst,r.data[j:])
	if n==len(dst){return n,nil}
	m,e:=r.parent.ReadAt(dst[n:],off+int64(n))
	return n+m,e
}

'''+o)
p.write_text(s)
