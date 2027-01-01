import sys,pathlib,hashlib
p=pathlib.Path(sys.argv[1]);b=p.read_bytes()
assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()=='6f5741f0d18cad7c1c7cc4a8ace186d51525c23b'
s=b.decode()
a=s.index('type deriveHeader struct {');z=s.index('\n}',a)
s=s[:z]+'\n\tknownTar4977 bool'+s[z:]
a=s.index('type deriveRun struct {');z=s.index('\n}',a)
s=s[:z]+'\n\ttarScratch4977 []byte'+s[z:]
needle='''\t\t\t} else {
\t\t\t\terr = sink.file(hd.Name, h, tr, nil, 0, nil)
\t\t\t}
\t\tcase tar.TypeSymlink:'''
assert s.count(needle)==1
s=s.replace(needle,'''\t\t\t} else {
\t\t\t\th.knownTar4977 = !seek && !sparse && hd.Typeflag == tar.TypeReg
\t\t\t\terr = sink.file(hd.Name, h, tr, nil, 0, nil)
\t\t\t}
\t\tcase tar.TypeSymlink:''')
a=s.index('func (w *deriveWriter) file(')
z=s.index('\n\tif in != nil {',a)
s=s[:z]+'''
 if deriveTarReuse4977 && h.knownTar4977 && in == nil && zipKey == nil && h.size >= 16<<10 && h.size <= 1<<20 {
  n:=int(h.size)
  if cap(rn.tarScratch4977)<n{rn.tarScratch4977=make([]byte,n)}
  b:=rn.tarScratch4977[:n]
  if _,err:=io.ReadFull(data,b);err!=nil{return fmt.Errorf("tar member %s: %w",name,err)}
  sum:=sha256.Sum256(b)
  want:=hex.EncodeToString(sum[:]);key:="tar-sha256:"+want
  w.members=append(w.members,deriveMember{Key:key,Path:rel})
  if at,ok:=rn.members[key];ok{
   g,p,_:=strings.Cut(at,"\\x00");var gen uint64
   fmt.Sscan(g,&gen)
   if rd:=rn.readers[gen];rd!=nil{
    i,err:=rd.Stat(p)
    if err==nil&&i.Type==0&&i.Size==h.size{
     old,err:=rd.openInfo(i);if err!=nil{return err}
     f,err:=rn.out.OpenFile(full,os.O_RDWR|os.O_CREATE|os.O_EXCL,0o644);if err!=nil{return err}
     err=rn.x.place(f,0,old.composeInput(),0,h.size,nil)
     if err==nil{err=f.finish(want,h.attr())}
     if err=errors.Join(err,f.Close());err!=nil{return fmt.Errorf("tar member %s from generation %d: %w",name,gen,err)}
     rn.work.MembersReused++
     rn.work.Decoded+=h.size
     return w.xattrs(full,h)
    }
   }
  }
  data=bytes.NewReader(b)
 }
'''+s[z:]
# Explicit test-only selector (not production implementation).
s=s[:a]+'var deriveTarReuse4977 bool\n\n'+s[a:]
pathlib.Path(sys.argv[2]).write_text(s)
