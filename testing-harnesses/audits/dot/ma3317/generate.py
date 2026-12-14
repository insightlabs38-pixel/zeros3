from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
q='n, err := io.Copy(spool, io.LimitReader(response.Body, limit))'
assert s.count(q)==1
s=s.replace(q,'''ma3317Spool.Add(1)
    var n int64
    if ma3317Borrow.Load(){
        scratch:=getClassBuf(32<<10)
        n,err=io.CopyBuffer(spool,io.LimitReader(response.Body,limit),*scratch)
        putClassBuf(scratch)
    }else{
        n,err=io.Copy(spool,io.LimitReader(response.Body,limit))
    }''')
q='block := make([]byte, authImportBatchFrame)'
assert s.count(q)==1
s=s.replace(q,'''size:=authImportBatchFrame
        if ma3317RightSize.Load(){size=int(min(int64(size),decoded))}
        ma3317FrameCalls.Add(1)
        ma3317FrameBytes.Add(int64(size))
        block:=make([]byte,size)''')
s+='\nvar ma3317Borrow,ma3317RightSize atomic.Bool\nvar ma3317Spool,ma3317FrameCalls,ma3317FrameBytes atomic.Int64\n'
b.write_text(s)
