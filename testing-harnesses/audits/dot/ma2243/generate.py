from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2241/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func buildRemoteReadIndex('); z=s.index('\n// parseRemoteReadIndex',a)
q=s[a:z]
old='func buildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {'
assert q.count(old)==1
q=q.replace(old,old+'''
 return ma2243BuildRemoteReadIndex(f,size,id,objectOffset,nil)
}

var ma2243RawCopiesAvoided atomic.Int64
func ma2243BuildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64, direct []byte) ([]byte,error) {
''')
old='''			buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
			if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
				return nil, err
			}
			if sha256.Sum256(buf) != e.sha {'''
assert q.count(old)==1
q=q.replace(old,'''            var raw []byte
            if direct!=nil && e.off<=uint64(len(direct)) && uint64(e.logical)<=uint64(len(direct))-e.off {
                raw=direct[e.off:e.off+uint64(e.logical)]
                ma2243RawCopiesAvoided.Add(int64(e.logical))
            }else{
			    buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
			    if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
				    return nil, err
			    }
                raw=buf
            }
			if sha256.Sum256(raw) != e.sha {''')
q=q.replace('sha256.Sum256(buf[lo:min(int64(e.logical), hi)])','sha256.Sum256(raw[lo:min(int64(e.logical), hi)])')
s=s[:a]+q+s[z:]
old='ri,err:=buildRemoteReadIndex(proof,m.Size,m.ID,m.Offset)'
assert s.count(old)==1
s=s.replace(old,'''var direct []byte
    if mode==4 {direct=data[m.Offset:m.Offset+m.Size]}
    ri,err:=ma2243BuildRemoteReadIndex(proof,m.Size,m.ID,m.Offset,direct)''')
assert s.count('if mode==3 {singleMax=4<<20}')==1
s=s.replace('if mode==3 {singleMax=4<<20}','if mode>=3 {singleMax=4<<20}')
p.write_text(s)
