from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
old='''	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(f, rgPlanCacheEntry+1))
	f.Close()
	payload, ok := rgPlanCacheOpen(b, kind, k)'''
new='''    f,err:=os.Open(p)
    var b []byte
    shadow:=false
    if os.IsNotExist(err)&&(kind=='D'||kind=='E'){
        if pack:=ma3197Shadow.Load();pack!=nil {
            b=pack.frame(p)
            shadow=b!=nil
            if shadow{err=nil}
        }
    }
    if err!=nil{return nil}
    if !shadow{
        b,err=io.ReadAll(io.LimitReader(f,rgPlanCacheEntry+1))
        f.Close()
    }
    payload,ok:=rgPlanCacheOpen(b,kind,k)'''
assert s.count(old)==1
s=s.replace(old,new)
old='''	_ = os.Chtimes(p, now, now) // recency for eviction
	c.use(p)'''
new='''    if shadow{ma3197ShadowHits.Add(1)}else{
        _=os.Chtimes(p,now,now)
    }
    c.use(p)'''
assert s.count(old)==1
s=s.replace(old,new)
at=s.index('func (c *rgPlanCache) get(')
helper='''type ma3197Pos struct { offset int64; length int }
type ma3197Index struct { file *os.File; directory string; rows map[string]ma3197Pos }

var ma3197Shadow atomic.Pointer[ma3197Index]
var ma3197ShadowHits atomic.Int64

func (i *ma3197Index) frame(path string) []byte{
    if filepath.Dir(path)!=i.directory{return nil}
    r,ok:=i.rows[filepath.Base(path)]
    if !ok{return nil}
    b:=make([]byte,r.length)
    if _,err:=i.file.ReadAt(b,r.offset);err!=nil{return nil}
    return b
}

'''
s=s[:at]+helper+s[at:]
b.write_text(s)
