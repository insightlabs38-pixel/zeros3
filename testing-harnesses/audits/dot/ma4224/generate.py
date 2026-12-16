from pathlib import Path
import sys
a,inc,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (g *rgGraph) zn7OptOver(')
j=s.index('// pcGet',i)
p=s[i:j]
def one(p,x,y):
    assert p.count(x)==1,(x,p.count(x))
    return p.replace(x,y)
p=one(p,'mode := ma4208Mode.Load()','mode:=ma4208Mode.Load()\n var baseSpans []rgCopy\n var baseLens []int64\n var baseOK bool')
p=one(p,'if mode == 2 {\n\t\t\t\tobserve = q.layout\n\t\t\t}', '''if mode>=2 {
                observe=func(obj *ncNumcoreObject,dir,sz int64){
                     q.layout(obj,dir,sz)
                     if mode==3 && !q.capped {baseSpans,baseLens,baseOK=ma4224BaseSpans(g,bases,obj)}
                }
            }''')
p=one(p,'if precise && mode == 2 {','if precise && mode >= 2 {')
p=one(p,'o.copies = []rgCopy{{tpos: 0, n: min(nd.size, g.nodes[bases[0]].size), off: 0, base: 0}}','''if mode==3 && precise && baseOK{
        o.dicts,o.dictN=baseSpans,baseLens
        ma4224BaseOffers.Add(1)
        ma4224BaseIntervals.Add(int32(len(baseSpans)))
    } else {
        o.copies = []rgCopy{{tpos: 0, n: min(nd.size, g.nodes[bases[0]].size), off: 0, base: 0}}
    }''')
s=s[:i]+p+s[j:]
i=s.index('func (g *rgGraph) zn7Bases(')
j=s.index('func (g *rgGraph) zn7Inputs(',i)
p=s[i:j]
x='dt := nd.obj.t.Sub(g.nodes[u].obj.t)'
p=one(p,x,x+'''
        if m:=ma4224Epochs.Load();m!=nil{
            a,ok:=(*m)[nd.sha];b,ok2:=(*m)[g.nodes[u].sha]
            if ok&&ok2 {dt=time.Duration(a-b)*time.Second}
        }''')
b.write_text(s[:i]+p+s[j:]+"\n"+inc.read_text())
