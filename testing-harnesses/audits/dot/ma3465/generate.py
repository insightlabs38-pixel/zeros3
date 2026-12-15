from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3455/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
x='var ma3455Buffers atomic.Int32\n\n'
y='''nScratch:=maxSyncChunkBytes
    if ma3455Buffers.Load()&1!=0{
        nScratch=0
        for i:=range records{nScratch=max(nScratch,int(records[i].wire))}
    }
    scratch:=make([]byte,nScratch)'''
z='''maxChunk:=maxSyncChunkBytes
        if ma3455Buffers.Load()&2!=0{
            maxChunk=max(len(head),len(end))
            for i:=range records{maxChunk=max(maxChunk,int(records[i].wire))}
        }
        buf:=make([]byte,0,maxChunk+128)'''
assert s.count(x)==s.count(y)==s.count(z)==1
s=s.replace(x,'').replace(y,'''nScratch:=0
    for i:=range records{nScratch=max(nScratch,int(records[i].wire))}
    scratch:=make([]byte,nScratch)''').replace(z,'''maxChunk:=max(len(head),len(end))
        for i:=range records{maxChunk=max(maxChunk,int(records[i].wire))}
        buf:=make([]byte,0,maxChunk+128)''')
assert 'ma3455' not in s
b.write_text(s)
