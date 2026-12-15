from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func txnRedo(');j=s.index('// txnSharedWaits',i)
v=s[i:j]
p=v.index('\tif size > u.off {')
q=v.index('\n\tfireTestHook(hookTxnRedoBeforeWrite)',p)
v=v[:p]+'''    if size > u.off {
        if err:=txnRetainOldTail(f,jdir,u.off,size-u.off);err!=nil{return 0,err}
    }'''+v[q:]
helper='''// txnRetainOldTail keeps an immutable byte prefix of what redo will
// replace. Large old tails use a bounded copy but retain the same cap.
func txnRetainOldTail(f *os.File,jdir string,off,n int64)error{
    q:=filepath.Join(jdir,"quarantine",fmt.Sprintf("txn-redo-%d-%d",off,time.Now().UnixNano()))
    path:=filepath.Join(q,"visibility.tail")
    if n < 128<<10 {
        old,err:=readRange(f,off,n)
        if err!=nil{return err}
        if err=os.MkdirAll(q,0o755);err!=nil{return err}
        if err=writeFileDurable(q,path,old);err!=nil{return err}
    }else{
        if err:=os.MkdirAll(filepath.Dir(q),0o755);err!=nil{return err}
        err:=os.Mkdir(q,0o755)
        created:=err==nil
        if err!=nil && !errors.Is(err,fs.ErrExist){return err}
        if err:=txnWriteTailStream(q,path,io.NewSectionReader(f,off,min(n,2*segHardMax())));err!=nil{
            if created { _=os.Remove(q) }
            return err
        }
    }
    return syncDir(filepath.Dir(q))
}

func txnWriteTailStream(dir,path string,r io.Reader)error{
    tmp,err:=os.CreateTemp(dir,"zs3-*.tmp")
    if err!=nil{return err}
    name:=tmp.Name()
    defer os.Remove(name)
    if _,err=io.Copy(tmp,r);err!=nil{
        tmp.Close();return err
    }
    if err=tmp.Sync();err!=nil{
        tmp.Close();return err
    }
    if err=tmp.Close();err!=nil{return err}
    return os.Rename(name,path)
}

'''
k=s.index('// txnRedo runs')
b.write_text(s[:k]+helper+s[k:i]+v+s[j:])
