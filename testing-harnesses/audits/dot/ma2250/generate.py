from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2240/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func buildRemoteReadIndex(');z=s.index('\n// parseRemoteReadIndex',a);q=s[a:z]
needle='func buildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {'
assert q.count(needle)==1
q=q.replace(needle,needle+'''
 return buildRemoteReadIndexWithBuffer(f,size,id,objectOffset,nil)
}

// When provided, stable is the immutable full input of f. Its contents are
// used within this call only and are never retained in the returned index.
func buildRemoteReadIndexWithBuffer(f io.ReaderAt,size int64,id string,objectOffset int64,stable []byte)([]byte,error){
''')
old='''			buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
			if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
				return nil, err
			}
			if sha256.Sum256(buf) != e.sha {'''
assert q.count(old)==1
q=q.replace(old,'''            var raw []byte
            if e.off<=uint64(len(stable)) && uint64(e.logical)<=uint64(len(stable))-e.off {
                raw=stable[e.off:e.off+uint64(e.logical)]
            }else{
                buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
                if _, err := f.ReadAt(buf, int64(e.off)); err != nil {return nil,err}
                raw=buf
            }
            if sha256.Sum256(raw) != e.sha {''')
old='sha256.Sum256(buf[lo:min(int64(e.logical), hi)])'
assert q.count(old)==1;q=q.replace(old,'sha256.Sum256(raw[lo:min(int64(e.logical), hi)])')
s=s[:a]+q+s[z:]
old='''view:=bytes.NewReader(data[m.Offset:m.Offset+m.Size])
  id,err:=readPackIndexIdentity(view,m.Size)
  if err!=nil{return nil,err}
  ri,err:=buildRemoteReadIndex(view,m.Size,m.ID,m.Offset)'''
assert s.count(old)==1
s=s.replace(old,'''stable:=data[m.Offset:m.Offset+m.Size]
  view:=bytes.NewReader(stable)
  id,err:=readPackIndexIdentity(view,m.Size)
  if err!=nil{return nil,err}
  ri,err:=buildRemoteReadIndexWithBuffer(view,m.Size,m.ID,m.Offset,stable)''')
p.write_text(s)
