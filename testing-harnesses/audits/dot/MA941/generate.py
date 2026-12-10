from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma939/source/zeros3.go').read_text()
a=s.index('func (b *repBuilder) encodeGit(')
z=s.index('// A standalone idx has no closed dependency',a)
r=s[a:z]
old='var pack *repGTPack'
assert r.count(old)==1
r=r.replace(old,'''var parser io.ReaderAt=input
 if size>=512<<10 {
  cached:=&ma941GitParseReader{r:src,size:size}
  parser=repGitBudgetSource{src:cached,budget:&b.budget}
 }
 var pack *repGTPack''')
old='pack, err = repGTParsePackAt(input, size, algo, repGitLimits())'
assert r.count(old)==1
r=r.replace(old,'pack, err = repGTParsePackAt(parser,size,algo,repGitLimits())')
old='if err == nil {\n\t\t\tvar decoded int64'
assert r.count(old)==1
r=r.replace(old,'''if err==nil {
   // Stop page prefetch before random object resolution. Logical reads
   // through either source are charged by the same original budget.
   pack.src=io.NewSectionReader(input,0,size)
   var decoded int64''')
helper='''const ma941GitPageSize=32<<10
type ma941GitPage struct{start int64; b []byte; valid bool}
type ma941GitParseReader struct{
 r io.ReaderAt
 size int64
 pages [2]ma941GitPage
 next int
}
func (r *ma941GitParseReader) ReadAt(dst []byte,off int64)(int,error){
 if off<0||len(dst)==0||len(dst)>ma941GitPageSize/2||off>=r.size||int64(len(dst))>r.size-off{return r.r.ReadAt(dst,off)}
 copied:=0
 for copied<len(dst){
  start:=off & ^int64(ma941GitPageSize-1)
  slot:=-1
  for i:=range r.pages{if r.pages[i].valid&&r.pages[i].start==start{slot=i;break}}
  if slot==-1{
   slot=r.next
   page:=&r.pages[slot]
   if page.b==nil{page.b=make([]byte,ma941GitPageSize)}
   page.b=page.b[:min(r.size-start,ma941GitPageSize)]
   n,err:=r.r.ReadAt(page.b,start)
   if n!=len(page.b){page.valid=false;if err==nil{err=io.ErrUnexpectedEOF};return copied,err}
   page.start,page.valid=start,true
  }
  r.next=(slot+1)%len(r.pages)
  n:=copy(dst[copied:],r.pages[slot].b[off-start:]);off+=int64(n);copied+=n
 }
 return copied,nil
}
\n'''
(p/'candidate/zeros3.go').write_text(s[:a]+helper+r+s[z:])
