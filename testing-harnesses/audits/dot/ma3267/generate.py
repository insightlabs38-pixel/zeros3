from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func (s *Store) reachabilityScanOpts(");j=s.index("// Root category 4",i)
r=s[i:j]
k="uploads = s.snapshotUploads()"
assert r.count(k)==1
r=r.replace(k,"""if ma3267PartRoots.Load(){uploads=s.ma3267SnapshotPartRoots()}else{uploads=s.snapshotUploads()}""")
s=s[:i]+r+s[j:]
s+='''
// Laboratory-only capture for reachability, not an inventory of sessions.
var ma3267PartRoots atomic.Bool

func(s *Store) ma3267SnapshotPartRoots() []*multipartUpload{
    s.mu.Lock()
    defer s.mu.Unlock()
    var out []*multipartUpload
    for _,up:=range s.uploads{
        if len(up.parts)==0{continue}
        if out==nil{out=make([]*multipartUpload,0,min(256,len(s.uploads)))}
        frozen:=*up
        frozen.parts=maps.Clone(up.parts)
        out=append(out,&frozen)
    }
    return out
}
'''
b.write_text(s)
