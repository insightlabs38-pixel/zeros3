from pathlib import Path
from tempfile import TemporaryDirectory
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
with TemporaryDirectory(dir=b.parent) as td:
 t=Path(td)/'sparse.go'
 subprocess.run([sys.executable,str(r/'ma3442/generate.py'),str(a),str(t)],check=True)
 s=t.read_text();i=s.index('func ma3442CopySparseTail(');j=s.index('// txnRedo runs',i)
 helper=s[i:j]
helper=helper.replace('ma3442CopySparseTail','txnWriteSparseTail')
helper=helper.replace('n<1<<20','n<8<<20')
p='        if ma3442NoSeek.Load(){e=syscall.EINVAL}\n'
assert helper.count(p)==1;helper=helper.replace(p,'')
# Extent discovery is advisory. The original stream decides errors on
# the bytes; if the source shortened during CopyN, let that stream
# preserve the capsule's original EOF-prefix handling.
pattern='if errors.Is(e,syscall.EINVAL)||errors.Is(e,syscall.ENOTSUP){return false,nil}\n        if e!=nil{return true,e}'
assert helper.count(pattern)==2
helper=helper.replace(pattern,'if e!=nil{return false,nil}')
pattern='if _,e=io.CopyN(tmp,io.NewSectionReader(src,first,next-first),next-first);e!=nil{return true,e}'
assert helper.count(pattern)==1
helper=helper.replace(pattern,'''if _,e=io.CopyN(tmp,io.NewSectionReader(src,first,next-first),next-first);e!=nil{
            if errors.Is(e,io.EOF)||errors.Is(e,io.ErrUnexpectedEOF){return false,nil}
            return true,e
        }''')
assert 'ma3442' not in helper
subprocess.run([sys.executable,str(r/'ma3443/generate.py'),str(a),str(b)],check=True)
s=b.read_text();i=s.index('// txnRedo runs')
s=s[:i]+helper+s[i:]
p='''        if err:=txnWriteTailStream(q,path,io.NewSectionReader(f,off,min(n,2*segHardMax())));err!=nil{
            if created { _=os.Remove(q) }
            return err
        }'''
assert s.count(p)==1
s=s.replace(p,'''        limit:=min(n,2*segHardMax())
        handled,err:=txnWriteSparseTail(f,q,path,off,limit)
        if !handled&&err==nil{
            err=txnWriteTailStream(q,path,io.NewSectionReader(f,off,limit))
        }
        if err!=nil{
            if created { _=os.Remove(q) }
            return err
        }''')
b.write_text(s)
