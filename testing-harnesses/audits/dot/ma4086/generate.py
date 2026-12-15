from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func repMDPlaneChunks(')
j=s.index('\nfunc ',i+1)
p=s[i:j]
old='out := make([]byte, len(b))'
assert p.count(old)==1
p=p.replace(old,'''return ma4086PlaneChunksInto(make([]byte,len(b)),b,w,e)
}

func ma4086PlaneChunksInto(out,b []byte,w,e int)[]byte{''')
s=s[:i]+p+s[j:]
i=s.index('type repModelPlaneReader struct')
j=s.index('func repModelHops',i)
p=s[i:j]
old='out          []byte'
assert p.count(old)==1
p=p.replace(old,'''out          []byte
    raw          []byte''')
old='raw := make([]byte, int(n))'
assert p.count(old)==1
p=p.replace(old,'''var raw []byte
        if ma4086Mode&1!=0{
            if cap(r.raw)<int(n){r.raw=make([]byte,int(n))}
            raw=r.raw[:n]
        }else{
            raw=make([]byte,int(n))
        }''')
old='r.out = repMDPlaneChunks(raw, r.width, r.elems)'
assert p.count(old)==1
p=p.replace(old,'''if ma4086Mode&2!=0{
            if cap(r.out)<int(n){r.out=make([]byte,int(n))}
            r.out=ma4086PlaneChunksInto(r.out[:n],raw,r.width,r.elems)
        }else{
            r.out=repMDPlaneChunks(raw,r.width,r.elems)
        }''')
b.write_text(s[:i]+p+s[j:])
