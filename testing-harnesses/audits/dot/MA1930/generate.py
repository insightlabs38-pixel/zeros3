"""Compare private scratch for query directories whose decoded copy is discarded."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func openAuthSimilarityRun(")
b=s.index("// lookup bounds reads",a)
v=s[a:b].replace("func openAuthSimilarityRun(src io.ReaderAt, size int64)","func ma1930Open(src io.ReaderAt, size int64, scratch *ma1930Scratch)")
old="directory := make([]byte, int(layout.base)-layout.header)"
assert v.count(old)==1
v=v.replace(old,"""dirBytes:=int(layout.base)-layout.header
 if cap(scratch.raw)<dirBytes{scratch.raw=make([]byte,dirBytes)}
 directory:=scratch.raw[:dirBytes]
 if cap(scratch.typed)<dirBytes/4{scratch.typed=make([]uint32,dirBytes/4)}""")
old="directory: make([]uint32, len(directory)/4)"
assert v.count(old)==1
v=v.replace(old,"directory: scratch.typed[:dirBytes/4]")
old="reader := bufio.NewReaderSize(io.TeeReader(body, verified), 64<<10)"
assert v.count(old)==1
v=v.replace(old,"""input:=io.TeeReader(body,verified)
 var reader *bufio.Reader
 if ma1930Mode==1{
  reader=bufio.NewReaderSize(input,64<<10)
 }else{
  capacity:=scanBufSize(size-layout.base-4,64<<10)
  if scratch.body==nil||scratch.body.Size()<capacity{
   scratch.body=bufio.NewReaderSize(input,capacity)
  }else{
   scratch.body.Reset(input)
  }
  reader=scratch.body
  defer reader.Reset(nil)
 }""")
old="sha.Sum(r.digest[:0])\n\treturn r, nil"
assert v.count(old)==1
v=v.replace(old,"sha.Sum(r.digest[:0])\n r.directory=nil\n\treturn r, nil")
decl="""
var ma1930Mode int

// Scratch belongs to one verifier goroutine. The returned run never
// retains the borrowed directory; its existing ReaderAt fallback remains.
type ma1930Scratch struct {
 raw []byte
 typed []uint32
 body *bufio.Reader
}

"""
s=s[:b]+decl+v+s[b:]
i=s.index("func openVerifiedAuthSimilarityRun(")
j=s.index("func (s *Store) publishAuthSimilarityStage(",i)
v=s[i:j].replace("func openVerifiedAuthSimilarityRun(f *os.File, report authSimilarityStageReport, desc authSimilarityStageRun)","func ma1930Verified(f *os.File, report authSimilarityStageReport, desc authSimilarityStageRun, scratch *ma1930Scratch)")
v=v.replace("openAuthSimilarityRun(f, st.Size())","ma1930Open(f, st.Size(), scratch)")
s=s[:j]+v+s[j:]
i=s.index("func openAuthSimilarityQuery(")
j=s.index("func (q *authSimilarityQuery) close(",i)
v=s[i:j]
old="for i, desc := range report.Runs {"
assert v.count(old)==1
v=v.replace(old,"var scratch ma1930Scratch\n "+old)
old="run, err := openVerifiedAuthSimilarityRun(f, report, desc)"
assert v.count(old)==1
v=v.replace(old,"""var run *authSimilarityRun
  if ma1930Mode!=0&&i<len(report.Runs)-authSimilarityCachedDirectories{
   run,err=ma1930Verified(f,report,desc,&scratch)
  }else{run,err=openVerifiedAuthSimilarityRun(f,report,desc)}""")
p.write_text(s[:i]+v+s[j:])
