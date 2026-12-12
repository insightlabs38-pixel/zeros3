from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) offloadObject(');z=s.index('\nfunc ',a+6);q=s[a:z]
old='io.NewSectionReader(f, 0, m.info.size)'
assert q.count(old)==1
q=q.replace(old,'io.NewSectionReader(ma2231PackReader{f,0}, 0, m.info.size)')
old='for _, r := range readers {\n\t\tr.(io.Seeker).Seek(0, io.SeekStart)\n\t}'
assert q.count(old)==1
q=q.replace(old,old+'\n ma2231Upload.Store(true)\n defer ma2231Upload.Store(false)')
old='id, err := readPackIndexIdentity(files[i], m.info.size)'
assert q.count(old)==1
q=q.replace(old,'id, err := readPackIndexIdentity(ma2231PackReader{files[i],2},m.info.size)')
old='buildRemoteReadIndex(files[i], m.info.size, m.info.id, members[i].Offset)'
assert q.count(old)==1
q=q.replace(old,'buildRemoteReadIndex(ma2231PackReader{files[i],3},m.info.size,m.info.id,members[i].Offset)')
extra='''type ma2231PackReader struct{ r io.ReaderAt; phase int }
var ma2231Reads,ma2231Bytes [4]atomic.Int64
var ma2231Upload atomic.Bool
func (r ma2231PackReader) ReadAt(p []byte,off int64)(int,error){
 i:=r.phase
 if i==0&&ma2231Upload.Load(){i=1}
 n,e:=r.r.ReadAt(p,off)
 ma2231Reads[i].Add(1)
 ma2231Bytes[i].Add(int64(n))
 return n,e
}

'''
p.write_text(s[:a]+extra+q+s[z:])
