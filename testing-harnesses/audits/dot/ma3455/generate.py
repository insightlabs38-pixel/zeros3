from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (srv *Server) handleNativeStream(')
j=s.index('\nfunc ',i+5)
v=s[i:j]
p='scratch := make([]byte, maxSyncChunkBytes)'
assert v.count(p)==1
v=v.replace(p,'''nScratch:=maxSyncChunkBytes
    if ma3455Buffers.Load()&1!=0{
        nScratch=0
        for i:=range records{nScratch=max(nScratch,int(records[i].wire))}
    }
    scratch:=make([]byte,nScratch)''')
s=s[:i]+'var ma3455Buffers atomic.Int32\n\n'+v+s[j:]
i=s.index('func postNativeStream(');j=s.index('\nfunc ',i+5)
v=s[i:j]
p='buf := make([]byte, 0, maxSyncChunkBytes+128)'
assert v.count(p)==1
v=v.replace(p,'''maxChunk:=maxSyncChunkBytes
        if ma3455Buffers.Load()&2!=0{
            maxChunk=max(len(head),len(end))
            for i:=range records{maxChunk=max(maxChunk,int(records[i].wire))}
        }
        buf:=make([]byte,0,maxChunk+128)''')
b.write_text(s[:i]+v+s[j:])
