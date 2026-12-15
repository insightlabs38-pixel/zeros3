from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
p='func (s *Store) reachUploadsLocked() []reachUpload {'
assert s.count(p)==1
s=s.replace(p,'''var ma3391FlatMultipart atomic.Bool

'''+p+'''
    if ma3391FlatMultipart.Load(){return s.ma3391ReachUploadsFlat()}
''')
i=s.index('// snapshotUploadsLocked copies')
p='''// The whole roster has one lifetime. Keep per-upload capacity isolated
// so sorting or appending to one session cannot overwrite its neighbor.
func (s *Store) ma3391ReachUploadsFlat() []reachUpload {
    n,parts:=0,0
    for _,up:=range s.uploads{
        if len(up.parts)>0{n++;parts+=len(up.parts)}
    }
    out:=make([]reachUpload,0,n)
    slab:=make([]*multipartPart,0,parts)
    for _,up:=range s.uploads{
        if len(up.parts)==0{continue}
        lo:=len(slab)
        for _,p:=range up.parts{slab=append(slab,p)}
        hi:=len(slab)
        out=append(out,reachUpload{up.bucket,up.key,up.uploadID,slab[lo:hi:hi]})
    }
    return out
}

'''
b.write_text(s[:i]+p+s[i:])
