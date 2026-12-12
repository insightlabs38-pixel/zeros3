from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func copySparse(')
b=s.index('// backupSkip',a)
v=s[a:b].replace('func copySparse(dst, src *os.File, size int64, h hash.Hash) error {','func ma1980Sparse(dst,src *os.File,size int64,h hash.Hash,workspace *[]byte)error{')
assert v.count('buf := make([]byte, 1<<20)')==1
v=v.replace('buf := make([]byte, 1<<20)','',1)
old='''for p := data; p < hole; {
			n := int(min(int64(len(buf)), hole-p))'''
assert v.count(old)==1
v=v.replace(old,'''if data<hole{
   want:=int(min(int64(1<<20),hole-data))
   if cap(*workspace)<want{
    capacity:=1<<bits.Len(uint(max(want,4<<10)-1))
    *workspace=make([]byte,capacity)
   }
  }
  for p:=data;p<hole;{
   buf:=(*workspace)[:cap(*workspace)]
   n:=int(min(int64(len(buf)),hole-p))''',1)
s=s[:b]+v+s[b:]
a=s.index('func captureStore(')
b=s.index('type backupInventoryLine',a)
v=s[a:b]
v=v.replace('func captureStore(src, dst string, inv io.Writer, managed []byte)','func ma1980Capture(src,dst string,inv io.Writer,managed []byte)',1)
v=v.replace('var st captureStats','var st captureStats\n var workspace []byte',1)
v=v.replace('copyFileSparse(sp, dp, h)','ma1980FileSparse(sp,dp,h,&workspace)',1)
v=v.replace('func copyFileSparse(src, dst string, h hash.Hash)','func ma1980FileSparse(src,dst string,h hash.Hash,workspace *[]byte)',1)
v=v.replace('copySparse(out, in, fi.Size(), h)','ma1980Sparse(out,in,fi.Size(),h,workspace)',1)
p.write_text(s[:b]+v+s[b:])
