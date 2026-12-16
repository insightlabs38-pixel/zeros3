from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4176","MA4188")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('[]int32{0, -8, 16 << 10, 64 << 10}','[]int32{0,-8,-16,-24}')
put('count := 0','count,external := 0,0')
put('if s.Off >= footer {', 'if s.Off >= footer {\n if s.Kind==repPQSegFrameComp{external++}')
put('wantParts := int64(1)','''wantParts:=int64(1)
                    expectExternal:=int64(-1)
                    if width==-16{wantParts=(footerLen+(16<<10)-1)/(16<<10);expectExternal=wantParts}
                    if width==-24{wantParts=(footerLen-8+(16<<10)-1)/(16<<10)+1;expectExternal=wantParts-1}
                    if expectExternal>=0&&int64(external)!=expectExternal { t.Fatal("expected external frames",width,external,expectExternal) }''')
put('parts=%d regular','parts=%d external=%d regular')
put('footerLen, count, regular','footerLen, count,external,regular')
b.write_text(s)
