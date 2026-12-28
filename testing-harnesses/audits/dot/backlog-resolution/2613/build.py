from pathlib import Path
import difflib
base=Path('/tmp/zs-base235/zeros3.go').read_text()
s=base
def replace(old,new):
 global s
 assert s.count(old)==1,(old,s.count(old))
 s=s.replace(old,new,1)
replace('scratch  string\n}\n\n// chunk returns the verified bytes of one chunk.','scratch  string\n\tforwardBusy atomic.Bool\n}\n\n// chunk returns the verified bytes of one chunk.')
replace('// copyFile writes the object to the new file w, leaving blocks of zeros as holes, and checks its digest.',Path('studies/2613/forward.go.part').read_text()+'\n// copyFile writes the object to the new file w, leaving blocks of zeros as holes, and checks its digest.')
a=s.index('func (f *SnapshotFile) copyFile('); b=s.index('\nvar exportZeros',a)
part=s[a:b]
part=part.replace('hole := false\n\tfor off', '''hole := false
 used,err:=f.tryArchiveForward(func(p []byte,off int64)error{
  h.Write(p);var e error;hole,e=writeSparse(w,p,off);return e
 })
 if err!=nil{return err}
 if !used {
 for off''',1)
part=part.replace('\n\tif hex.EncodeToString(h.Sum(nil))', '\n }\n\tif hex.EncodeToString(h.Sum(nil))',1)
s=s[:a]+part+s[b:]
a=s.index('func (f *SnapshotFile) writeTar(');b=s.index('// VolumeTar ',a)
part=s[a:b]
part=part.replace('h := sha256.New()\n\tfor off','''h := sha256.New()
 used,err:=f.tryArchiveForward(func(p []byte,_ int64)error{
  h.Write(p);n,e:=tw.Write(p);if e==nil&&n!=len(p){return io.ErrShortWrite};return e
 })
 if err!=nil{return err}
 if !used {
 for off''',1)
part=part.replace('\n\tif hex.EncodeToString(h.Sum(nil))','\n }\n\tif hex.EncodeToString(h.Sum(nil))',1)
s=s[:a]+part+s[b:]
Path('studies/2613/native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
