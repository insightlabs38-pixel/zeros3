from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4188","MA4202")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put('[]int32{0, -8, -16, -24}','[]int32{0,-8,-24,-32,-40,-48}')
put('''if expectExternal >= 0 && int64(external) != expectExternal {''','''if width==-32||width==-40||width==-48{
                        stride:=int64(16<<10)
                        if width!=-32{stride=8<<10}
                        wantParts=(footerLen-8+stride-1)/stride+1
                        expectExternal=wantParts-1
                    }
                    if expectExternal >= 0 && int64(external) != expectExternal {''')
put('{"suffix16", int64(len(raw)) - (16 << 10), 16 << 10},','''{"suffix4",int64(len(raw))-(4<<10),4<<10},
                       {"suffix8",int64(len(raw))-(8<<10),8<<10},
                       {"suffix16",int64(len(raw))-(16<<10),16<<10},
                       {"suffix32",int64(len(raw))-(32<<10),32<<10},''')
put('got != 8','got != 11')
b.write_text(s)
