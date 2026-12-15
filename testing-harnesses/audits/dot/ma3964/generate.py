from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
subprocess.run([sys.executable,'ma3908/generate.py',str(a),str(b),str(c)],check=True)
s=b.read_text().replace('ma3908Mode','ma3964Mode')
x='func selectMaintRewriteBytes(packs []packUsage, budget int64, rep *MaintReport) []packUsage {'
assert s.count(x)==1
s=s.replace(x,'''func selectMaintRewriteBytes(packs []packUsage, budget int64, rep *MaintReport) []packUsage {
    return ma3964Select(packs,budget,rep,ma3964Mode==1)
}
func (s *Store) ma3964Guarded(packs []packUsage,budget int64,rep *MaintReport) []packUsage {
    start:=*rep
    cr,sr:=start,start
    candidate:=ma3964Select(slices.Clone(packs),budget,&cr,true)
    stock:=ma3964Select(packs,budget,&sr,false)
    selectorReport:=sr
    if slices.EqualFunc(candidate,stock,func(a,b packUsage)bool{return a.idx==b.idx}){
      *rep=sr
      return s.maintFitSpace(stock,rep)
    }
    stockFit:=s.maintFitSpace(stock,&sr)
    if sr.SpaceDeferred!=start.SpaceDeferred {
      *rep=sr
      return stockFit
    }
    candidateFit:=s.maintFitSpace(candidate,&cr)
    if cr.SpaceDeferred!=start.SpaceDeferred{
      // Admissions/free space can move during the two checks. Do not
      // reuse an older acceptance if the newer check saw pressure.
      *rep=selectorReport
      return s.maintFitSpace(stock,rep)
    }
    *rep=cr
    return candidateFit
}
func ma3964Select(packs []packUsage,budget int64,rep *MaintReport,useMask bool) []packUsage {''')
x='if ma3964Mode!=0 {'
assert s.count(x)==1
s=s.replace(x,'if useMask {')
x='return s.maintFitSpace(selectMaintRewriteBytes(sel, opt.MaxRewriteBytes, rep), rep)'
assert s.count(x)==1
s=s.replace(x,'''if ma3964Mode==2{return s.ma3964Guarded(sel,opt.MaxRewriteBytes,rep)}
        '''+x)
b.write_text(s)
