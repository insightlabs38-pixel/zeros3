from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]); s=a.read_text()
lo=s.index('func (r *remoteStore) prefetch(key')
hi=s.index('// ---- persistent page cache',lo)
p=s[lo:hi]
x='\t\tbytes := (last - first + 1) * remotePageBytes\n'
assert p.count(x)==1
p=p.replace(x,'''        if ma3802Mode!=0 && (last-first+1)*remotePageBytes>remoteCacheBytes/2 {
           clip:=remoteCacheBytes/(2*remotePageBytes)
           if ma3802Mode==2 {clip/=4}
           if clip==0{return}
           last=first+clip-1
        }
'''+x)
b.write_text(s[:lo]+p+s[hi:])
