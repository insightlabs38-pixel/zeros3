from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
proto=(p.parent/'ma941/candidate/zeros3.go').read_text()
start=proto.index('const ma941GitPageSize');end=proto.index('func (b *repBuilder) encodeGit(',start)
helper=proto[start:end].replace('ma941Git','repGit')
a0=' r io.ReaderAt'
a1=' if off<0||len(dst)==0'
assert helper.count(a0)==1 and helper.count(a1)==1
helper=helper.replace(a0,' r *manifestReaderAt').replace(a1,' if r.r.s.rep.stopping.Load(){return 0,errRepBuildStopped}\n'+a1)

a=s.index('func (b *repBuilder) encodeGit(');b=s.index('// A standalone idx has no closed dependency',a)
r=s[a:b]
old='var pack *repGTPack'
assert r.count(old)==1
r=r.replace(old,'''parseInput:=io.ReaderAt(input)
 windowed:=false
 if m,ok:=src.(*manifestReaderAt);ok&&size>=4<<20 {
   parseInput=repGitBudgetSource{src:&repGitParseReader{r:m,size:size},budget:&b.budget}
   windowed=true
 }
 var pack *repGTPack''')
old='pack, err = repGTParsePackAt(input, size, algo, repGitLimits())'
assert r.count(old)==1
r=r.replace(old,'pack,err=repGTParsePackAt(parseInput,size,algo,repGitLimits())')
old='if err == nil {\n\t\t\tvar decoded int64'
assert r.count(old)==1
r=r.replace(old,'''if err==nil {
   // Only the structural parse has monotone enough reads for this window.
   // Keep the ordinary input and budget for subsequent random resolution.
   if windowed {pack.src=io.NewSectionReader(input,0,size)}
   var decoded int64''')
(p/'source/zeros3.go').write_text(s[:a]+helper+r+s[b:])
