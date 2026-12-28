from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a[:80],s.count(a));s=s.replace(a,b)
rep('''\torder  []int32 // units by rank
\tnext   int     // in order: the first that may still be read ahead''','''\torder  []int32 // units by rank
\taskedUnits []int32 // exact outstanding demand, guarded by mu
\tnext   int     // in order: the first that may still be read ahead''')
rep('''\t\t\tg.units[i].state, g.units[i].asked = ckgReading, false''','''\t\t\tg.clearAsked(i)
\t\t\tg.units[i].state = ckgReading''')
a='''\tfor i := range g.units { // waiting consumers are few; this is a scan of what they want
\t\tif u := &g.units[i]; u.asked && (u.state == ckgCold || u.state == ckgLet) {
\t\t\tif best < 0 || u.want < g.units[best].want || u.want == g.units[best].want && u.rank < g.units[best].rank {
\t\t\t\tbest = i
\t\t\t}
\t\t}
\t}
\tif best >= 0 {
\t\tg.units[best].asked = false
\t\treturn best
\t}''';b='''\tfor _, at := range g.askedUnits {
\t\ti:=int(at)
\t\tif u := &g.units[i]; u.asked && (u.state == ckgCold || u.state == ckgLet) {
\t\t\tif best<0 || u.want<g.units[best].want || u.want==g.units[best].want && (u.rank<g.units[best].rank || u.rank==g.units[best].rank && i<best) {best=i}
\t\t}
\t}
\tif best>=0 {g.clearAsked(best);return best}''';rep(a,b)
a='''// pick chooses the next unit to read, under g.mu: one that a consumer waits for, else the next one ahead if it fits.''';b='''// ask and clearAsked maintain the exact small set of explicitly waiting units.
// Both are called under g.mu; repeated asks only improve priority. Unordered
// removal is safe because pick retains the old lowest-unit-index tie break.
func (g *ckGroupState) ask(i int32,prio int) {
\tu:=&g.units[i]
\tif !u.asked {g.askedUnits=append(g.askedUnits,i)}
\tu.asked,u.want=true,prio
}
func (g *ckGroupState) clearAsked(i int) {
\tu:=&g.units[i]
\tif !u.asked {return}
\tu.asked=false
\tfor k,x:=range g.askedUnits {if int(x)==i {last:=len(g.askedUnits)-1;g.askedUnits[k]=g.askedUnits[last];g.askedUnits=g.askedUnits[:last];return}}
}
'''+a;rep(a,b)
rep('''\t\t\t\tu.asked, u.want = true, prio
\t\t\t\tg.cond.Broadcast()''','''\t\t\t\tg.ask(i,prio)
\t\t\t\tg.cond.Broadcast()''')
p=Path('/workspace/scratch/59970b1bf780/zs-2774-candidate.go');p.write_text(s);subprocess.run(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt','-w',str(p)],check=True)
r=subprocess.run(['diff','-u','--label','a/zeros3.go','--label','b/zeros3.go',sys.argv[1],str(p)],capture_output=True);assert r.returncode==1;Path('studies/2774/native.patch').write_bytes(r.stdout)
