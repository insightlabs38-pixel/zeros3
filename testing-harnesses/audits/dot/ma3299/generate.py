from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
assert s.count("ep.uploads = s.snapshotUploadsLocked()")==1
s=s.replace("ep.uploads = s.snapshotUploadsLocked()",
'''if ma3299SkipEmpty.Load(){
        ep.uploads=s.captureMultipartEpochRoots()
    }else{
        ep.uploads=s.snapshotUploadsLocked()
    }''')
s+='''
var ma3299SkipEmpty atomic.Bool
// The epoch needs the captured parts only. Caller holds Store.mu.
func (s *Store) captureMultipartEpochRoots() []*multipartUpload {
    var out []*multipartUpload
    for _,up:=range s.uploads{
        if len(up.parts)==0{continue}
        if out==nil{out=make([]*multipartUpload,0,len(s.uploads))}
        cp:=*up
        cp.parts=maps.Clone(up.parts)
        out=append(out,&cp)
    }
    return out
}
'''
b.write_text(s)
