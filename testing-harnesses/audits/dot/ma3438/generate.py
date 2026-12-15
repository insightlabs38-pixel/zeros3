from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func txnRedo(');j=s.index('// txnSharedWaits',i)
v=s[i:j]
x='''		old, err := readRange(f, u.off, size-u.off)
		if err != nil {
			return 0, err
		}'''
y='''		if err := writeFileDurable(q, filepath.Join(q, "visibility.tail"), old); err != nil {
			return 0, err
		}'''
assert v.count(x)==v.count(y)==1
v=v.replace(x,'''        stream:=ma3438Stream.Load() && size-u.off>=128<<10
        var old []byte
        if !stream{
            old,err=readRange(f,u.off,size-u.off)
            if err!=nil{return 0,err}
        }''')
v=v.replace(y,'''        final:=filepath.Join(q,"visibility.tail")
        if stream {
            n:=min(size-u.off,2*segHardMax())
            err=ma3438WriteQuarantine(q,final,io.NewSectionReader(f,u.off,n))
        }else{
            err=writeFileDurable(q,final,old)
        }
        if err!=nil{return 0,err}''')
helper='''var ma3438Stream atomic.Bool

func ma3438WriteQuarantine(dir,path string,r io.Reader) error {
    tmp,err:=os.CreateTemp(dir,"zs3-*.tmp")
    if err!=nil{return err}
    name:=tmp.Name()
    defer os.Remove(name)
    if _,err:=io.Copy(tmp,r);err!=nil{
        tmp.Close();return err
    }
    if err:=tmp.Sync();err!=nil{
        tmp.Close();return err
    }
    if err:=tmp.Close();err!=nil{return err}
    return os.Rename(name,path)
}

'''
k=s.index('// txnRedo runs')
b.write_text(s[:k]+helper+s[k:i]+v+s[j:])
