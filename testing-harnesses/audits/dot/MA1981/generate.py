from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func checkBackupImage('); b=s.index('// ---- verify, list, release',a)
st=s[a:b].replace('func checkBackupImage(artifact string, fn func(backupInventoryLine)) error {','func ma1981Verify(artifact string, fn func(backupInventoryLine), sparse bool, sourceBytes *int64) error {')
old='''		if _, err := io.Copy(h, io.LimitReader(f, l.size+1)); err != nil {
			return err
		}'''
assert st.count(old)==1
st=st.replace(old,'''   blocks, ok := fi.Sys().(*syscall.Stat_t)
   if sparse && ok && l.size >= 1<<20 && blocks.Blocks <= l.size/1024 {
    n, err := ma1981SparseHash(h,f,l.size)
    *sourceBytes += n
    if err != nil { return err }
   } else {
    n, err := io.Copy(h,io.LimitReader(f,l.size+1))
    *sourceBytes += n
    if err != nil { return err }
   }''')
st+='''
func ma1981SparseHash(dst hash.Hash, f *os.File, size int64) (srcBytes int64, err error) {
 var off int64
 var buf []byte
 for off<size {
  data, err := f.Seek(off,seekData)
  end:=size
  switch {
  case errors.Is(err,syscall.ENXIO):
   data=size
  case err!=nil || data<off:
   data=off
  default:
   if end,err=f.Seek(data,seekHole); err!=nil||end<=data||end>size { end=size }
  }
  data=min(data,size)
  for z:=data-off;z>0;{
   n:=min(z,int64(len(zeroPage)))
   dst.Write(zeroPage[:n])
   z-=n
  }
  if data<end && len(buf)==0 { buf=make([]byte,32<<10) }
  for i:=data;i<end;{
   n:=min(end-i,int64(len(buf)))
   k,err:=f.ReadAt(buf[:n],i)
   srcBytes+=int64(k)
   if k!=int(n) {
    if err==nil||err==io.EOF {err=io.ErrUnexpectedEOF}
    return srcBytes,err
   }
   dst.Write(buf[:n])
   i+=n
  }
  off=end
 }
 return srcBytes,nil
}
'''
p.write_text(s[:b]+st+s[b:])
