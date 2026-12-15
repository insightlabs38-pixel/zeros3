from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
c=b.with_suffix('.3942.in')
subprocess.run([sys.executable,'ma3918/prepare.py',str(a),str(c)],check=True)
s=c.read_text().replace('MA3918','MA3942').replace('ma3918Mode','ma3942Mode')
c.unlink()
s=s.replace('range []int{1,8,32}','range []int{1,2}')
x='roster := []int{3, 12, 5, 8, 9, 4, 10, 6, 7}'
assert s.count(x)==1
s=s.replace(x,x+'\n  baseRoster:=slices.Clone(roster);roster=append(roster,baseRoster...);roster=append(roster,baseRoster...)')
s=s.replace('if i == 0 {','if i == 0 || (scale==1 && i>=len(baseRoster)){')
s=s.replace('i*25+j+fixture*256,(8<<10)*scale','i*25+j+fixture*4096,8<<10')
s=s.replace('budget:=baseBudget*int64(scale)','budget:=baseBudget')
s=s.replace('if len(cand) < 6 || len(cand) > 64 {','''partial:=0
              for _,x:=range cand{if !x.fullyDead(){partial++}}
              if len(cand)<=12||partial<5||((partial>12)!=(scale==2)){
                t.Fatalf("holdout topology scale=%d total=%d partial=%d",scale,len(cand),partial)
              }
              if len(cand) < 6 || len(cand) > 64 {''')
s=s.replace('source!=pre.RewriteSourceBytes','source!=pre.RewriteSourceBytes||source==0')
s=s.replace('int64(len(cand))}','int64(partial)}')
s=s.replace('scale=%d fixture=%d budget=%d arm=%d source=', 'scale=%d fixture=%d budget=%d arm=%d cand=%d partial=%d source=')
s=s.replace('scale,fixture,budget,arm,source','scale,fixture,budget,arm,len(cand),partial,source')
b.write_text(s)
