from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3438/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
p='err=ma3438WriteQuarantine(q,final,io.NewSectionReader(f,u.off,n))'
assert s.count(p)==1
s=s.replace(p,'''var handled bool
            if ma3442Sparse.Load(){
                handled,err=ma3442CopySparseTail(f,q,final,u.off,n)
            }
            if !handled&&err==nil{
                err=ma3438WriteQuarantine(q,final,io.NewSectionReader(f,u.off,n))
            }''')
idx=s.index('// txnRedo runs')
s=s[:idx]+'''var ma3442Sparse, ma3442NoSeek atomic.Bool

func ma3442CopySparseTail(src *os.File, dir,path string,off,n int64)(bool,error){
    base,e:=src.Stat()
    if e!=nil||n<1<<20{return false,nil}
    st,ok:=base.Sys().(*syscall.Stat_t)
    if !ok || st.Blocks*512>=base.Size()-(128<<10){return false,nil}
    // lseek changes the offset on its open description. Never seek the
    // descriptor the journal verifier and owner redo share.
    ext,e:=os.Open(src.Name())
    if e!=nil{return false,nil}
    defer ext.Close()
    fi,e:=ext.Stat()
    if e!=nil||!os.SameFile(base,fi)||base.Size()!=fi.Size()||!base.ModTime().Equal(fi.ModTime()){return false,nil}
    n=min(n,max(0,base.Size()-off))
    end:=off+n
    tmp,e:=os.CreateTemp(dir,"zs3-*.tmp")
    if e!=nil{return true,e}
    name:=tmp.Name();defer os.Remove(name);defer tmp.Close()
    for at:=off;at<end;{
        first,e:=ext.Seek(at,seekData)
        if ma3442NoSeek.Load(){e=syscall.EINVAL}
        if errors.Is(e,syscall.ENXIO){break}
        if errors.Is(e,syscall.EINVAL)||errors.Is(e,syscall.ENOTSUP){return false,nil}
        if e!=nil{return true,e}
        if first>=end{break}
        next,e:=ext.Seek(first,seekHole)
        if errors.Is(e,syscall.EINVAL)||errors.Is(e,syscall.ENOTSUP){return false,nil}
        if e!=nil{return true,e}
        next=min(end,next)
        if first<at||next<=first{return false,nil}
        if _,e=tmp.Seek(first-off,io.SeekStart);e!=nil{return true,e}
        if _,e=io.CopyN(tmp,io.NewSectionReader(src,first,next-first),next-first);e!=nil{return true,e}
        at=next
    }
    // Refuse to publish a holes decision for a changed source snapshot.
    now,e:=src.Stat()
    if e!=nil||base.Size()!=now.Size()||!base.ModTime().Equal(now.ModTime()){return false,nil}
    if e=tmp.Truncate(n);e!=nil{return true,e}
    if e=tmp.Sync();e!=nil{return true,e}
    if e=tmp.Close();e!=nil{return true,e}
    return true,os.Rename(name,path)
}

'''+s[idx:]
b.write_text(s)
