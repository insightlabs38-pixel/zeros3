from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
start='// get returns an entry\'s payload, or nil.'
assert s.count(start)==1
s=s.replace(start,'''var ma3191CachedReader atomic.Bool
var ma3191ReadReused atomic.Int64
var ma3191Readers sync.Pool

func ma3191OpenPayload(p []byte)([]byte,error){
    if !ma3191CachedReader.Load(){
        return io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(p)),rgPlanCacheEntry+1))
    }
    src:=bytes.NewReader(p)
    var r io.ReadCloser
    if old:=ma3191Readers.Get();old!=nil{
        r=old.(io.ReadCloser)
        if err:=r.(flate.Resetter).Reset(src,nil);err!=nil{return nil,err}
        ma3191ReadReused.Add(1)
    }else{
        r=flate.NewReader(src)
    }
    b,err:=io.ReadAll(io.LimitReader(r,rgPlanCacheEntry+1))
    src.Reset(nil) // reader keeps the wrapper, not this entry's compressed bytes
    _=r.Close()
    ma3191Readers.Put(r)
    return b,err
}

'''+start)
old='payload, err = io.ReadAll(io.LimitReader(flate.NewReader(bytes.NewReader(payload)), rgPlanCacheEntry+1))'
assert s.count(old)==1
s=s.replace(old,'payload, err = ma3191OpenPayload(payload)')
b.write_text(s)
