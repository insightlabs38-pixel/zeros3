import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a='// agOpenGroup indexes one group file.\n'
assert s.count(a)==1
v='''// agReadGroupBytes reads at most the observed group extent, retaining
// ReadAll's short-EOF and non-EOF error semantics. Normal bounded groups
// can allocate exactly once instead of growing a large intermediate slice.
// Unusually large groups keep the original streaming-growth behavior.
func agReadGroupBytes(r io.ReaderAt,n int64)([]byte,error) {
 rd:=io.NewSectionReader(r,0,n)
 if n<0||n>2<<20{return io.ReadAll(rd)}
 b:=make([]byte,int(n))
 off:=0
 for off<len(b){
  got,err:=rd.Read(b[off:])
  off+=got
  if err==io.EOF{return b[:off],nil}
  if err!=nil{return b[:off],err}
 }
 return b,nil
}

'''
s=s.replace(a,v+a,1)
r=[('io.ReadAll(io.NewSectionReader(f, 0, g.size))','agReadGroupBytes(f, g.size)',1),('io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))','agReadGroupBytes(g.f, fi.Size())',1),('io.ReadAll(io.NewSectionReader(g.f, 0, g.end))','agReadGroupBytes(g.f, g.end)',2)]
for a,b,n in r:assert s.count(a)==n;s=s.replace(a,b)
p.write_text(s)
