from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
lo=s.index('func (r *remoteStore) prefetch(key')
hi=s.index('// ---- persistent page cache',lo)
p=s[lo:hi]
x='\tfor _, x := range merged {'
assert p.count(x)==1
p=p.replace(x,'''    var sawOversize bool
    suffix:=2*remotePageBytes
'''+x)
x='\t\tif !reserveBudget(&r.ahead, bytes, remoteCacheBytes/2) {'
assert p.count(x)==1
p=p.replace(x,'''        if ma3830Mode!=0 && bytes>remoteCacheBytes/2 {
           sawOversize=true
           continue
        }
        if ma3830Mode==2 && sawOversize && bytes>suffix{
           continue
        }
'''+x)
x='\t\t// Admitted before any page is acquired:'
assert p.count(x)==1
p=p.replace(x,'''        if ma3830Mode==2 && sawOversize {suffix-=bytes}
'''+x)
b.write_text(s[:lo]+p+s[hi:])
